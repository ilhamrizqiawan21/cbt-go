#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 2 || ! $2 =~ ^[A-Za-z0-9_]+$ || ${#2} -gt 64 ]]; then
    echo 'Pemakaian: cbt-restore.sh berkas.sql.gz nama_database' >&2
    exit 1
fi

arsip=$1
db=$2
cnf=${CBT_RESTORE_CNF-/etc/cbt-go/restore.cnf}
unggahan=${CBT_RESTORE_UPLOAD_DIR:-}
klien=(mysql)
if [[ -n $cnf ]]; then
    klien+=(--defaults-extra-file="$cnf")
fi
klien+=(--batch --skip-column-names)

gzip -t -- "$arsip"
akhir=$(gzip -dc -- "$arsip" | tail -n 1)
if [[ $akhir != '-- Dump completed '* ]]; then
    echo 'Dump database tidak lengkap.' >&2
    exit 1
fi

mulai=$SECONDS
jumlah=$("${klien[@]}" -e "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA='$db'")
if [[ $jumlah != 0 ]]; then
    echo 'Database tujuan sudah berisi tabel.' >&2
    exit 1
fi
# Validasi dan siapkan gambar sebelum menulis ke database tujuan.
metadata=$(mktemp)
staging=
trap 'rm -f -- "$metadata"; if [[ -n $staging ]]; then rm -rf -- "$staging"; fi' EXIT
gzip -dc -- "$arsip" | sed -n '/^-- CBT_UPLOAD /p' >"$metadata"
if [[ -s $metadata ]]; then
    if [[ -z $unggahan || ! -d $unggahan || ! -w $unggahan || ! -x $unggahan ]]; then
        echo 'Isi CBT_RESTORE_UPLOAD_DIR dengan direktori unggahan tujuan yang dapat ditulis.' >&2
        exit 1
    fi
    staging=$(mktemp -d -- "$unggahan/.cbt-restore.XXXXXXXX")
    while IFS= read -r baris; do
        muatan=${baris#-- CBT_UPLOAD }
        nama=${muatan%% *}
        if [[ ! $nama =~ ^[0-9a-f]{32}\.(jpg|png)$ || $muatan == "$nama" || -e $staging/$nama ]]; then
            echo 'Entri unggahan dalam backup tidak sah atau ganda.' >&2
            exit 1
        fi
        printf '%s' "${muatan#* }" | base64 --decode >"$staging/$nama"
        chgrp --reference="$unggahan" -- "$staging/$nama"
        chmod 0640 -- "$staging/$nama"
        if [[ -e $unggahan/$nama || -L $unggahan/$nama ]]; then
            if [[ -L $unggahan/$nama || ! -f $unggahan/$nama ]] ||
                ! cmp -s -- "$staging/$nama" "$unggahan/$nama"; then
                echo "Unggahan tujuan berbeda: $nama" >&2
                exit 1
            fi
            rm -- "$staging/$nama"
        fi
    done <"$metadata"
fi

"${klien[@]}" -e "CREATE DATABASE IF NOT EXISTS \`$db\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
gzip -dc -- "$arsip" | sed '/^-- CBT_UPLOAD /d' | "${klien[@]}" --binary-mode --database="$db"
if [[ -n $staging ]]; then
    shopt -s nullglob
    for berkas in "$staging"/*; do
        ln -T -- "$berkas" "$unggahan/${berkas##*/}"
    done
fi
tabel=$("${klien[@]}" --database="$db" -e 'SHOW TABLES')
while IFS= read -r nama; do
    [[ -n $nama ]] || continue
    kutip=${nama//\`/\`\`}
    jumlah=$("${klien[@]}" --database="$db" -e "SELECT COUNT(*) FROM \`$kutip\`")
    printf '%s\t%s\n' "$nama" "$jumlah"
done <<< "$tabel"
printf 'Pemulihan selesai dalam %s detik.\n' "$((SECONDS - mulai))"
