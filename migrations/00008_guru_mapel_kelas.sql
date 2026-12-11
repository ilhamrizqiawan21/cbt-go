-- +statement
CREATE TABLE guru_mapel_kelas (
  pengguna_id BIGINT UNSIGNED NOT NULL,
  mapel_id BIGINT UNSIGNED NOT NULL,
  kelas_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (pengguna_id, mapel_id, kelas_id),
  CONSTRAINT fk_gmk_guru_mapel FOREIGN KEY (pengguna_id, mapel_id)
    REFERENCES guru_mapel(pengguna_id, mapel_id) ON DELETE CASCADE,
  CONSTRAINT fk_gmk_kelas FOREIGN KEY (kelas_id) REFERENCES kelas(id)
) ENGINE=InnoDB
