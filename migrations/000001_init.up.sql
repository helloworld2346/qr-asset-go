CREATE TABLE departments (
    id         CHAR(26)     NOT NULL PRIMARY KEY,
    name       VARCHAR(128) NOT NULL,
    code       VARCHAR(32)  NOT NULL UNIQUE,
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted TINYINT(1)   NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE users (
    id            CHAR(26)     NOT NULL PRIMARY KEY,
    username      VARCHAR(64)  NOT NULL UNIQUE,
    password_hash VARCHAR(72)  NOT NULL,
    role          ENUM('admin','user') NOT NULL,
    department_id CHAR(26)     NULL,
    is_locked     TINYINT(1)   NOT NULL DEFAULT 0,
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted    TINYINT(1)   NOT NULL DEFAULT 0,
    INDEX idx_users_department (department_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE locations (
    id            CHAR(26)     NOT NULL PRIMARY KEY,
    name          VARCHAR(128) NOT NULL,
    department_id CHAR(26)     NULL,
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted    TINYINT(1)   NOT NULL DEFAULT 0,
    INDEX idx_locations_department (department_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE categories (
    id         CHAR(26)     NOT NULL PRIMARY KEY,
    name       VARCHAR(128) NOT NULL,
    code       VARCHAR(32)  NOT NULL UNIQUE,
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted TINYINT(1)   NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE attributes (
    id               CHAR(26)      NOT NULL PRIMARY KEY,
    code             VARCHAR(64)   NOT NULL UNIQUE,
    name             VARCHAR(128)  NOT NULL,
    data_type        ENUM('TEXT','TEXTAREA','NUMBER','DECIMAL','BOOLEAN',
                          'DATE','DATETIME','SELECT','MULTI_SELECT') NOT NULL,
    options          JSON          NULL,
    validation_regex VARCHAR(255)  NULL,
    created_at       DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted       TINYINT(1)    NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE category_attributes (
    category_id   CHAR(26)     NOT NULL,
    attribute_id  CHAR(26)     NOT NULL,
    is_required   TINYINT(1)   NOT NULL DEFAULT 0,
    default_value VARCHAR(255) NULL,
    sort_order    INT          NOT NULL DEFAULT 0,
    PRIMARY KEY (category_id, attribute_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE assets (
    id            CHAR(26)      NOT NULL PRIMARY KEY,
    code          CHAR(12)      NOT NULL UNIQUE,
    name          VARCHAR(128)  NOT NULL,
    category_id   CHAR(26)      NOT NULL,
    department_id CHAR(26)      NOT NULL,
    location_id   CHAR(26)      NULL,
    attributes    JSON          NULL,
    status        ENUM('IN_STOCK','IN_USE','MAINTENANCE','BROKEN',
                       'PENDING_LIQUIDATION','LIQUIDATED')
                  NOT NULL DEFAULT 'IN_STOCK',
    is_printed    TINYINT(1)    NOT NULL DEFAULT 0,
    created_by    CHAR(26)      NOT NULL,
    created_at    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted    TINYINT(1)    NOT NULL DEFAULT 0,
    INDEX idx_assets_category   (category_id),
    INDEX idx_assets_department (department_id),
    INDEX idx_assets_status     (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE asset_status_histories (
    id         CHAR(26)     NOT NULL PRIMARY KEY,
    asset_id   CHAR(26)     NOT NULL,
    old_status VARCHAR(24)  NULL,
    new_status VARCHAR(24)  NOT NULL,
    note       VARCHAR(255) NULL,
    changed_by CHAR(26)     NOT NULL,
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_status_hist_asset (asset_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE assignments (
    id            CHAR(26)     NOT NULL PRIMARY KEY,
    asset_id      CHAR(26)     NOT NULL,
    assignee_name VARCHAR(128) NOT NULL,
    assignee_code VARCHAR(32)  NULL,
    assigned_by   CHAR(26)     NOT NULL,
    assigned_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    returned_at   DATETIME     NULL,
    note          VARCHAR(255) NULL,
    INDEX idx_assignments_asset (asset_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE invalidated_tokens (
    jti        CHAR(36) NOT NULL PRIMARY KEY,
    expires_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE inventory_sessions (
    id         CHAR(26)     NOT NULL PRIMARY KEY,
    name       VARCHAR(128) NOT NULL,
    scope_type ENUM('DEPARTMENT','LOCATION','CATEGORY') NOT NULL,
    scope_id   CHAR(26)     NOT NULL,
    status     ENUM('OPEN','CLOSED') NOT NULL DEFAULT 'OPEN',
    started_by CHAR(26)     NOT NULL,
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ended_at   DATETIME     NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE inventory_scans (
    id            CHAR(26)   NOT NULL PRIMARY KEY,
    session_id    CHAR(26)   NOT NULL,
    asset_id      CHAR(26)   NOT NULL,
    is_unexpected TINYINT(1) NOT NULL DEFAULT 0,
    scanned_by    CHAR(26)   NOT NULL,
    created_at    DATETIME   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_scan (session_id, asset_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE audit_logs (
    id         CHAR(26)     NOT NULL PRIMARY KEY,
    actor_id   CHAR(26)     NOT NULL,
    action     VARCHAR(48)  NOT NULL,
    entity     VARCHAR(32)  NOT NULL,
    entity_id  CHAR(26)     NOT NULL,
    detail     JSON         NULL,
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_audit_entity (entity, entity_id),
    INDEX idx_audit_actor  (actor_id),
    INDEX idx_audit_time   (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
