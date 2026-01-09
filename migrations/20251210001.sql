DO
$$
   BEGIN
        IF
            NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'uint256') THEN
            CREATE DOMAIN UINT256 AS NUMERIC CHECK (VALUE >= 0 AND VALUE < POWER(CAST(2 AS NUMERIC), CAST(256 AS NUMERIC)) AND SCALE(VALUE) = 0);
        ELSE
            ALTER DOMAIN UINT256 DROP CONSTRAINT uint256_check;
            ALTER DOMAIN UINT256 ADD CHECK (VALUE >= 0 AND VALUE < POWER(CAST(2 AS NUMERIC), CAST(256 AS NUMERIC)) AND SCALE(VALUE) = 0);
        END IF;
   END
$$;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" cascade;

create table if not exists sys_log (
    guid          TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    action        VARCHAR(100) DEFAULT '',   -- 路径 --
    remark        VARCHAR(100) DEFAULT '',   -- 描述 --
    admin         VARCHAR(30)  DEFAULT '',   -- 操作管理员 --
    ip            VARCHAR(30)  DEFAULT '',   -- 操作管理员 IP --
    cate          SMALLINT DEFAULT 0,        -- 类型(0表示其他;1=>表示登陆;2=>表示财务操作) --
    status        SMALLINT DEFAULT -1,       -- 登陆状态(0=>成功;1=>失败) --
    asset         VARCHAR(255) DEFAULT '',   -- 币种 --
    before        VARCHAR(255) DEFAULT '',   -- 修改前 --
    after         VARCHAR(255) DEFAULT '',   -- 修改后 --
    user_id       UINT256 DEFAULT 0,
    order_number  VARCHAR(64) DEFAULT '',
    op            SMALLINT DEFAULT -1,       -- 操作类型(0添加;1编辑)
    created_at    TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_syslog_cate ON sys_log (cate);
CREATE INDEX idx_syslog_status ON sys_log (status);
CREATE INDEX idx_syslog_order_number ON sys_log (order_number);

create table if not exists auth (
    guid         TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    auth_name    VARCHAR(255) DEFAULT '',  -- 权限名称
    auth_url     VARCHAR(255) DEFAULT '',  -- 权限路径/接口地址
    user_id      VARCHAR(100)  NOT NULL,    -- 所属用户/管理员ID
    pid          INT DEFAULT 0,            -- 父级权限ID
    sort         INT DEFAULT 0,            -- 排序
    icon         VARCHAR(255) DEFAULT '',  -- 图标
    is_show      INT DEFAULT 1,            -- 是否显示(1显示;0隐藏)
    status       INT DEFAULT 1,            -- 状态(1启用;0禁用)
    create_id    INT DEFAULT 0,            -- 创建人ID
    update_id    INT DEFAULT 0,            -- 修改人ID
    created_at   TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_auth_user_id   ON auth (user_id);
CREATE INDEX idx_auth_pid       ON auth (pid);
CREATE INDEX idx_auth_create_id ON auth (create_id);
CREATE INDEX idx_auth_update_id ON auth (update_id);

create table if not exists role (
    guid         TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    role_name    VARCHAR(100) DEFAULT '', -- 角色名称 --
    detail       VARCHAR(255) DEFAULT '', -- 角色描述/说明 --
    status       INT DEFAULT 1,           -- 状态(1 启用; 0 禁用) --
    create_id    INT DEFAULT 0,           -- 创建人ID --
    update_id    INT DEFAULT 0,           -- 修改人ID --
    created_at   TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_role_role_name ON role (role_name);

create table if not exists role_auth (
    auth_id  VARCHAR(100) NOT NULL,
    role_id  VARCHAR(100) NOT NULL,
    PRIMARY KEY (auth_id, role_id)
);
CREATE INDEX idx_role_auth_role_id ON role_auth (role_id);

create table if not exists admin (
    guid          TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    login_name    VARCHAR(32)  NOT NULL UNIQUE,   -- 登录名 --
    real_name     VARCHAR(32)  UNIQUE,            -- 真实姓名 --
    password      VARCHAR(100) NOT NULL,          -- 密码(加密后) --
    role_ids      VARCHAR(255) DEFAULT '',        -- 角色 ID 列表（字符串存 JSON/CSV） --
    phone         VARCHAR(11) UNIQUE,             -- 手机号 --
    email         VARCHAR(32),                    -- 邮箱 --
    salt          VARCHAR(255) DEFAULT '',        -- 密码盐 --
    last_login    UINT256 DEFAULT 0,              -- 最后登录时间戳 --
    last_ip       VARCHAR(255) DEFAULT '',        -- 最后登录 IP --
    status        INT DEFAULT 1,                  -- 状态(1 启用;0 禁用) --
    create_id     INT DEFAULT 0,                  -- 创建人 --
    update_id     INT DEFAULT 0,                  -- 修改人 --
    created_at    TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_admin_status ON admin (status);
CREATE INDEX idx_admin_create_id ON admin (create_id);
CREATE INDEX idx_admin_update_id ON admin (update_id);
CREATE INDEX idx_admin_last_login ON admin (last_login);

CREATE TABLE exchange(
    guid               TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    name               VARCHAR(100) NOT NULL UNIQUE,
    config             JSONB,
    market_type        INT NOT NULL DEFAULT 1,
    status             VARCHAR(100) NOT NULL DEFAULT 'ACTIVE',
    created_at    TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_exchange_guid ON admin (guid);

CREATE TABLE option(
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    name                VARCHAR(100) NOT NULL UNIQUE,
    status              VARCHAR(100) NOT NULL DEFAULT 'ACTIVE',
    close_at            TIMESTAMP,
    created_at          TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_option_guid ON option(guid);

CREATE TABLE sub_option(
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    parent_option_guid  VARCHAR(500) NOT NULL,
    name                VARCHAR(100) NOT NULL UNIQUE,
    fee_rate            NUMERIC(16,8) NOT NULL DEFAULT 0,
    min_order_amount    NUMERIC(16,8) NOT NULL DEFAULT 0,
    middle_order_amount NUMERIC(16,8),
    max_order_amount    NUMERIC(16,8) NOT NULL DEFAULT 100000,
    status              VARCHAR(100) NOT NULL DEFAULT 'ACTIVE',
    close_at            TIMESTAMP,
    category            INT NOT NULL DEFAULT 1,
    created_at          TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_sub_option_guid ON sub_option(guid);

CREATE TABLE IF NOT EXISTS border (
    guid               TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    parent_order_guid  VARCHAR(500) NOT NULL DEFAULT '0',
    option_guid        VARCHAR(500) NOT NULL DEFAULT '0',
    side               VARCHAR(100) NOT NULL DEFAULT 'BUY',
    order_type         VARCHAR(100) NOT NULL DEFAULT '0',
    price              NUMERIC(32,16) NOT NULL DEFAULT 0,
    size               NUMERIC(32,16) NOT NULL DEFAULT 0,
    cost               NUMERIC(32,16) NOT NULL DEFAULT 0,
    fee                NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_size        NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_price       NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_cost        NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_fee         NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_at          TIMESTAMP NULL,
    progress           NUMERIC(32,16) NOT NULL DEFAULT 0,
    reverse_progress   NUMERIC(32,16) NULL,
    status             VARCHAR(100) NOT NULL DEFAULT 'wait',
    error_reason       TEXT,
    fee_asset_id       NUMERIC(78,0) NULL,
    fee_rate           NUMERIC(32,16) NOT NULL DEFAULT 0,
    fee_gap            NUMERIC(32,16) NOT NULL DEFAULT 0,
    price_gap          NUMERIC(32,16) NOT NULL DEFAULT 0,
    profit             NUMERIC(32,16) NOT NULL DEFAULT 0,
    policy_cls_name    VARCHAR(128) NOT NULL DEFAULT '',
    policy_status      VARCHAR(64) NOT NULL DEFAULT 'INIT',
    policy_name        VARCHAR(100) NULL,
    created_at         TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMP(0) NOT NULL DEFAULT NOW()
 );

CREATE TABLE IF NOT EXISTS dust_orders (
    guid            TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    border_guid     VARCHAR(500) NOT NULL UNIQUE,
    option_guid     VARCHAR(500) NOT NULL DEFAULT '0',
    side            VARCHAR(100) NOT NULL DEFAULT 'BUY',
    size            NUMERIC(38, 18) NOT NULL DEFAULT 0,
    status          VARCHAR(100) NOT NULL DEFAULT 'PENDING',
    info            JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_dust_orders_status ON dust_orders(status);

CREATE TABLE IF NOT EXISTS trade_orders (
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    parent_order_guid   VARCHAR(500) NOT NULL UNIQUE,
    option_guid         VARCHAR(500) NOT NULL DEFAULT 0,
    side                VARCHAR(100) NOT NULL DEFAULT 'BUY',
    order_type          VARCHAR(50) NOT NULL DEFAULT '0',
    price               NUMERIC(38, 18) NOT NULL DEFAULT 0,
    size                NUMERIC(38, 18) NOT NULL DEFAULT 0,
    cost                NUMERIC(38, 18) NOT NULL DEFAULT 0,
    fee                 NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_size         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_price        NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_cost         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_fee          NUMERIC(38, 18) NOT NULL DEFAULT 0,
    fee_gap             NUMERIC(38, 18) NOT NULL DEFAULT 0,
    price_gap           NUMERIC(38, 18) NOT NULL DEFAULT 0,
    profit              NUMERIC(38, 18) NOT NULL DEFAULT 0,
    status              VARCHAR(100) NOT NULL DEFAULT 'created',
    request_id          VARCHAR(128) NOT NULL UNIQUE,
    info                JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_orders_parent ON trade_orders(parent_order_guid);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_orders_request_id ON trade_orders(request_id);
CREATE INDEX IF NOT EXISTS idx_trade_orders_status ON trade_orders(status);
CREATE INDEX IF NOT EXISTS idx_trade_orders_symbol_status ON trade_orders(option_guid, status);

CREATE TABLE IF NOT EXISTS sub_orders(
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    parent_order_guid   VARCHAR(500) NOT NULL,
    option_guid         UINT256 NOT NULL DEFAULT 0,
    exchange_guid       VARCHAR(500) NOT NULL DEFAULT '0',
    side                VARCHAR(100) NOT NULL DEFAULT 'BUY',
    order_type          VARCHAR(50) NOT NULL DEFAULT '0',
    price               NUMERIC(38, 18) NOT NULL DEFAULT 0,
    size                NUMERIC(38, 18) NOT NULL DEFAULT 0,
    cost                NUMERIC(38, 18) NOT NULL DEFAULT 0,
    fee                 NUMERIC(38, 18) NOT NULL DEFAULT 0,
    trade_price         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    trade_size          NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_size         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_price        NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_cost         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    dealed_fee          NUMERIC(38, 18) NOT NULL DEFAULT 0,
    status              VARCHAR(100) NOT NULL DEFAULT 'created',
    error_reason        TEXT NOT NULL DEFAULT '',
    request_id          VARCHAR(128) NOT NULL DEFAULT '',
    rebalance_id        VARCHAR(128) NOT NULL DEFAULT '',
    info                JSONB NOT NULL DEFAULT '{}'::jsonb,
    retry_times         UINT256 NOT NULL DEFAULT 0,
    step                UINT256 NOT NULL,
    trade_type          VARCHAR(64),
    trade_amount        NUMERIC(38, 18),
    policy_cls_name     VARCHAR(128) NOT NULL DEFAULT '',
    created_at          TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_sub_orders_parent ON sub_orders(parent_order_guid);
CREATE INDEX IF NOT EXISTS idx_sub_orders_status ON sub_orders(status);
CREATE INDEX IF NOT EXISTS idx_sub_orders_step ON sub_orders(step);
CREATE INDEX IF NOT EXISTS idx_sub_orders_trade_type ON sub_orders(trade_type);
CREATE INDEX IF NOT EXISTS idx_sub_orders_exchange_status ON sub_orders(exchange_guid, status);

CREATE TABLE stat_order (
    guid                  TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    option_guid           UINT256 NOT NULL DEFAULT 0,
    order_type            VARCHAR(100) NOT NULL DEFAULT '0',
    buy_price             NUMERIC(32,16) NOT NULL DEFAULT 0,
    sell_price            NUMERIC(32,16) NOT NULL DEFAULT 0,
    buy_size              NUMERIC(32,16) NOT NULL DEFAULT 0,
    sell_size             NUMERIC(32,16) NOT NULL DEFAULT 0,
    net_size              NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_normal_size    NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_abnormal_size  NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_total_size     NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_normal_price   NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_abnormal_price NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_total_price    NUMERIC(32,16) NOT NULL DEFAULT 0,
    dealed_fee            NUMERIC(32,16) NOT NULL DEFAULT 0,
    calculated_profit     VARCHAR(100) NOT NULL DEFAULT 'uncalculate',
    calculated_effect     VARCHAR(100) NOT NULL DEFAULT 'uncalculate',
    calculated_risk       VARCHAR(100) NOT NULL DEFAULT 'uncalculate',
    finished_at           TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    normal_at             TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at            TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_stat_order_finished_at ON stat_order(finished_at);

CREATE TABLE fiat_snapshot (
    guid                  TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    period                UINT256 NOT NULL,
    fee_in                NUMERIC(32,16) NOT NULL DEFAULT 0,
    price_in              NUMERIC(32,16) NOT NULL DEFAULT 0,
    slot_price_in         NUMERIC(32,16) NOT NULL DEFAULT 0,
    slot_order_fee_in     NUMERIC(32,16) NOT NULL DEFAULT 0,
    total_pos_remove_in   NUMERIC(32,16) NOT NULL DEFAULT 0,
    fee_inp               NUMERIC(32,16) NOT NULL DEFAULT 0,
    price_inp             NUMERIC(32,16) NOT NULL DEFAULT 0,
    slot_price_inp        NUMERIC(32,16) NOT NULL DEFAULT 0,
    slot_order_fee_inp    NUMERIC(32,16) NOT NULL DEFAULT 0,
    total_pos_remove_inp  NUMERIC(32,16) NOT NULL DEFAULT 0,
    created_at            TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_fiat_snapshot_period ON fiat_snapshot(period);


CREATE TABLE IF NOT EXISTS assets_debt_snapshots (
    guid                    TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    block_mark              VARCHAR(128) NOT NULL DEFAULT '',
    option_guid             VARCHAR(500) NOT NULL DEFAULT '',
    total_uncollected       NUMERIC(38, 18) NOT NULL DEFAULT 0,
    uncollected             NUMERIC(38, 18) NOT NULL DEFAULT 0,
    uncollected_mm          NUMERIC(38, 18) NOT NULL DEFAULT 0,
    collected               NUMERIC(38, 18) NOT NULL DEFAULT 0,
    uncollected_fee         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_uncollected_fee   NUMERIC(38, 18) NOT NULL DEFAULT 0,
    collected_fee           NUMERIC(38, 18) NOT NULL DEFAULT 0,
    unpaid                  NUMERIC(38, 18) NOT NULL DEFAULT 0,
    unpaid_mm               NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_unpaid            NUMERIC(38, 18) NOT NULL DEFAULT 0,
    paid                    NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_assets            NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_debts             NUMERIC(38, 18) NOT NULL DEFAULT 0,
    assets_debts            NUMERIC(38, 18) NOT NULL DEFAULT 0,
    created_at              TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_assets_debt_snapshots_block ON assets_debt_snapshots(block_mark);
CREATE INDEX IF NOT EXISTS idx_assets_debt_snapshots_coin ON assets_debt_snapshots(option_guid);
CREATE INDEX IF NOT EXISTS idx_assets_debt_snapshots_block_coin ON assets_debt_snapshots(block_mark, option_guid);

CREATE TABLE IF NOT EXISTS assets_debt_daily (
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    daily_mark          VARCHAR(128) NOT NULL DEFAULT '',
    option_guid         VARCHAR(100) NOT NULL DEFAULT '',
    uncollected         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    uncollected_fee     NUMERIC(38, 18) NOT NULL DEFAULT 0,
    unpaid              NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_assets        NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_debts         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    assets_debts        NUMERIC(38, 18) NOT NULL DEFAULT 0,
    status              VARCHAR(100) NOT NULL DEFAULT 'unconfirmed',
    created_at          TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_assets_debt_daily_mark_coin ON assets_debt_daily(daily_mark, option_guid);
CREATE INDEX IF NOT EXISTS idx_assets_debt_daily_status ON assets_debt_daily(status);

CREATE TABLE IF NOT EXISTS period_profit (
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    period_time_mark    VARCHAR(128) NOT NULL DEFAULT '',
    option_guid         VARCHAR(500) NOT NULL DEFAULT '',
    gain_loss           DECIMAL(32,16) NOT NULL DEFAULT 0,
    profit_type         VARCHAR(64) NOT NULL DEFAULT 'daily',
    status              VARCHAR(64) NOT NULL DEFAULT 'unconfirmed',
    created_at          TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_period_profit_period_time_mark ON period_profit(period_time_mark);


CREATE TABLE IF NOT EXISTS profit_settle_record (
    guid               TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    cycle              VARCHAR(100) NOT NULL DEFAULT '',
    option_guid        VARCHAR(500) NOT NULL DEFAULT '',
    user_guid          VARCHAR(500) NOT NULL DEFAULT '',
    comfirmed_income   DECIMAL(32,16) NOT NULL DEFAULT 0,
    collected_income   DECIMAL(32,16) NOT NULL DEFAULT 0,
    collectable_income DECIMAL(32,16) NOT NULL DEFAULT 0,
    status             VARCHAR(64) NOT NULL DEFAULT 'confirmed',
    created_at         TIMESTAMP(0) NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMP(0) NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_profit_settle_record_cycle ON profit_settle_record(cycle);

