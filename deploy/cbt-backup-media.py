#!/usr/bin/env python3
"""Tambahkan unggahan yang cocok dengan snapshot mysqldump ke arsip CBT."""

import base64
import gzip
import json
import os
import re
import stat
import sys
from pathlib import Path

NAMA = re.compile(r"[0-9a-f]{32}\.(?:jpg|png)")
INSERT = re.compile(r"^INSERT INTO `(soal|bank_soal|pengaturan)` \(([^)]*)\) VALUES \((.*)\);$")
NILAI = re.compile(r"'((?:[^'\\]|\\.)*)'|([^,']+)")
ESCAPE = re.compile(r"\\(.)")
KARAKTER = {"0": "\0", "b": "\b", "n": "\n", "r": "\r", "t": "\t", "Z": "\x1a"}


def baca_nilai(teks):
    hasil = []
    awal = 0
    while awal < len(teks):
        cocok = NILAI.match(teks, awal)
        if cocok is None or (cocok.end() < len(teks) and teks[cocok.end()] != ","):
            raise ValueError("Baris INSERT snapshot tidak dapat dibaca.")
        kutip, biasa = cocok.groups()
        hasil.append(
            ESCAPE.sub(lambda m: KARAKTER.get(m[1], m[1]), kutip)
            if kutip is not None else (None if biasa == "NULL" else biasa)
        )
        awal = cocok.end() + 1
    return hasil


def rujukan(snapshot):
    hasil = set()
    with gzip.open(snapshot, "rt", encoding="utf-8") as sql:
        for baris in sql:
            if not baris.startswith(("INSERT INTO `soal` ", "INSERT INTO `bank_soal` ",
                                     "INSERT INTO `pengaturan` ")):
                continue
            cocok = INSERT.match(baris)
            if cocok is None:
                raise ValueError("Susunan INSERT snapshot tidak dikenal.")
            tabel, kepala, teks = cocok.groups()
            kolom = [k.strip().strip("`") for k in kepala.split(",")]
            data = dict(zip(kolom, baca_nilai(teks), strict=True))
            if tabel == "pengaturan":
                if data["kunci"] == "latar_sekolah" and data["nilai"]:
                    hasil.add(data["nilai"])
            else:
                if data["gambar"]:
                    hasil.add(data["gambar"])
                if data["tipe"] == "pg" and data["opsi"]:
                    for opsi in json.loads(data["opsi"]) or []:
                        if opsi.get("gambar"):
                            hasil.add(opsi["gambar"])
    if any(not NAMA.fullmatch(nama) for nama in hasil):
        raise ValueError("Snapshot berisi nama unggahan yang tidak sah.")
    return hasil


def tulis_media(snapshot, direktori, keluaran):
    dir_upload = Path(direktori)
    wajib = rujukan(snapshot)
    berkas = {
        p.name for p in dir_upload.iterdir()
        if NAMA.fullmatch(p.name) and not p.is_symlink() and p.is_file()
    }
    if not wajib <= berkas:
        raise ValueError(f"{len(wajib - berkas)} unggahan yang dirujuk snapshot tidak tersedia.")

    with gzip.open(keluaran, "wb") as arsip:
        for nama in sorted(berkas):
            path = dir_upload / nama
            try:
                with open(path, "rb", opener=lambda p, flags: os.open(p, flags | os.O_NOFOLLOW | os.O_NONBLOCK)) as sumber:
                    if not stat.S_ISREG(os.fstat(sumber.fileno()).st_mode):
                        raise ValueError(f"Unggahan bukan berkas biasa: {nama}")
                    isi = sumber.read()
            except FileNotFoundError:
                if nama in wajib:
                    raise
                continue
            if not isi and nama in wajib:
                raise ValueError(f"Unggahan yang dirujuk kosong: {nama}")
            arsip.write(b"-- CBT_UPLOAD " + nama.encode("ascii") + b" " + base64.b64encode(isi) + b"\n")


if __name__ == "__main__":
    try:
        tulis_media(*sys.argv[1:])
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as galat:
        sys.exit(f"Unggahan backup tidak lengkap: {galat}")
