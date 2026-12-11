-- +statement
CREATE TABLE pin_mapel (
  mapel_id BIGINT UNSIGNED NOT NULL,
  tingkat TINYINT UNSIGNED NOT NULL,
  pin CHAR(6) NOT NULL,
  diganti_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (mapel_id, tingkat),
  UNIQUE KEY uq_pin_mapel_tingkat_pin (tingkat, pin),
  CONSTRAINT fk_pin_mapel_mapel FOREIGN KEY (mapel_id) REFERENCES mapel(id) ON DELETE CASCADE
) ENGINE=InnoDB
-- +statement
ALTER TABLE sesi_login
  ADD COLUMN mapel_id BIGINT UNSIGNED NULL,
  ADD CONSTRAINT fk_sesi_login_mapel FOREIGN KEY (mapel_id) REFERENCES mapel(id) ON DELETE CASCADE
