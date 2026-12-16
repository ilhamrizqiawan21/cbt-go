#!/usr/bin/env bash
set -euo pipefail
umask 077

db=${CBT_BACKUP_DB:-cbt_sekolah_go}
cnf=${CBT_BACKUP_CNF:-/etc/cbt-go/backup.cnf}
dir=${CBT_BACKUP_DIR:-/var/backups/cbt-go}
salinan=${CBT_BACKUP_SALINAN:-}
retensi=${CBT_BACKUP_RETENSI_MENIT:-1440}
unggahan=${CBT_BACKUP_UPLOAD_DIR:-}

if [[ ! $db =~ ^[A-Za-z0-9_]+$ || ! $retensi =~ ^[1-9][0-9]*$ ]]; then
    echo 'Nama database atau retensi backup tidak sah.' >&2
    exit 1
fi
if [[ ! -f $cnf || ! -r $cnf ]] || (( (8#$(stat -Lc '%a' -- "$cnf") & 077) != 0 )); then
    echo 'Berkas konfigurasi backup harus dapat dibaca dan privat.' >&2
    exit 1
fi

unggahan_gagal=0
if [[ -n $unggahan ]] && [[ ! -d $unggahan || ! -r $unggahan || ! -x $unggahan ]]; then
    echo 'Direktori unggahan tidak dapat dibaca. Backup SQL tersimpan tanpa unggahan.' >&2
    unggahan=
    unggahan_gagal=1
fi

nama="$db-$(date +%Y%m%d-%H%M%S).sql.gz"
sementara=$(mktemp -- "$dir/.$nama.XXXXXXXX.part")
unggahan_sementara=
sementara_salinan=
trap 'rm -f -- "$sementara" "${unggahan_sementara:-}" "${sementara_salinan:-}"' EXIT

format=()
if [[ -n $unggahan ]]; then
    format=(--quote-names --complete-insert --skip-extended-insert)
fi

if ! mysqldump --defaults-extra-file="$cnf" --single-transaction --quick \
    --no-tablespaces --skip-triggers --skip-add-drop-table --set-gtid-purged=OFF \
    --default-character-set=utf8mb4 "${format[@]}" "$db" | gzip >"$sementara"; then
    echo 'Backup database gagal.' >&2
    exit 1
fi
if ! gzip -t -- "$sementara" || ! akhir=$(gzip -dc -- "$sementara" | tail -n 1) ||
    [[ $akhir != '-- Dump completed '* ]]; then
    echo 'Dump database tidak lengkap.' >&2
    exit 1
fi
if [[ -n $unggahan ]]; then
    if unggahan_sementara=$(mktemp -- "$dir/.$nama.XXXXXXXX.part") &&
        python3 "$(dirname -- "$0")/cbt-backup-media.py" "$sementara" "$unggahan" "$unggahan_sementara" &&
        cat -- "$sementara" >>"$unggahan_sementara" && gzip -t -- "$unggahan_sementara"; then
        mv -T -- "$unggahan_sementara" "$sementara"
    else
        echo 'Backup SQL tersimpan tanpa unggahan.' >&2
        unggahan_gagal=1
    fi
fi
if [[ ${CBT_BACKUP_BOLEH_UNDUH:-0} == 1 ]]; then
    chmod 0640 -- "$sementara"
fi
mv -T -- "$sementara" "$dir/$nama"

rotasi() {
    find "$1" -maxdepth 1 -regextype posix-extended -type f \
        -regex ".*/$db-[0-9]{8}-[0-9]{6}\\.sql\\.gz" -mmin "+$retensi" -delete
}

if [[ -z $salinan ]]; then
    echo 'Media kedua belum dikonfigurasi.' >&2
elif [[ ! -d $salinan || ! -w $salinan ]] ||
    { [[ ${CBT_BACKUP_WAJIB_MOUNT:-1} != 0 ]] && ! mountpoint -q -- "$salinan"; }; then
    echo 'Media kedua tidak tersedia. Backup utama tersimpan.' >&2
    exit 2
elif ! sementara_salinan=$(mktemp -- "$salinan/.$nama.XXXXXXXX.part") ||
    ! cp -- "$dir/$nama" "$sementara_salinan" ||
    ! mv -T -- "$sementara_salinan" "$salinan/$nama"; then
    echo 'Penyalinan gagal. Backup utama tersimpan.' >&2
    exit 2
else
    rotasi "$salinan"
fi
rotasi "$dir"
(( unggahan_gagal == 0 )) || exit 2
