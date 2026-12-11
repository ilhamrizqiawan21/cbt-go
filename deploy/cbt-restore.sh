#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 2 || ! $2 =~ ^[A-Za-z0-9_]+$ || ${#2} -gt 64 ]]; then
    echo 'Pemakaian: cbt-restore.sh berkas.sql.gz nama_database' >&2
    exit 1
fi

arsip=$1
db=$2
cnf=${CBT_RESTORE_CNF-/etc/cbt-go/restore.cnf}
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
"${klien[@]}" -e "CREATE DATABASE IF NOT EXISTS \`$db\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
gzip -dc -- "$arsip" | "${klien[@]}" --binary-mode --database="$db"
tabel=$("${klien[@]}" --database="$db" -e 'SHOW TABLES')
while IFS= read -r nama; do
    [[ -n $nama ]] || continue
    kutip=${nama//\`/\`\`}
    jumlah=$("${klien[@]}" --database="$db" -e "SELECT COUNT(*) FROM \`$kutip\`")
    printf '%s\t%s\n' "$nama" "$jumlah"
done <<< "$tabel"
printf 'Pemulihan selesai dalam %s detik.\n' "$((SECONDS - mulai))"
