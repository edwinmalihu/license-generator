CREATE DATABASE IF NOT EXISTS license_generator
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE license_generator;

CREATE TABLE IF NOT EXISTS admins (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  username VARCHAR(50) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  full_name VARCHAR(150) NOT NULL,
  is_active BOOLEAN DEFAULT TRUE,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uk_admins_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS license_keys (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  license_key VARCHAR(100) NOT NULL,
  tier ENUM('trial', 'enterprise') NOT NULL,
  duration_days INT NOT NULL,
  is_used BOOLEAN DEFAULT FALSE,
  used_by_device VARCHAR(255) DEFAULT NULL,
  used_at DATETIME DEFAULT NULL,
  client_name VARCHAR(200) DEFAULT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_license_keys_key (license_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS license_history (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  license_key VARCHAR(100) NOT NULL,
  device_fingerprint VARCHAR(255) NOT NULL,
  client_name VARCHAR(200) DEFAULT NULL,
  action ENUM('activate', 'trial', 'renew', 'validate') NOT NULL,
  tier ENUM('trial', 'enterprise') NOT NULL,
  expires_at DATETIME NOT NULL,
  ip_address VARCHAR(45) DEFAULT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_license_history_key (license_key),
  KEY idx_license_history_device (device_fingerprint)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
