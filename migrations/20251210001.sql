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
    user_id       BIGINT DEFAULT 0,
    order_number  VARCHAR(64) DEFAULT '',
    op            SMALLINT DEFAULT -1,       -- 操作类型(0添加;1编辑)
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_syslog_cate ON sys_log (cate);
CREATE INDEX idx_syslog_status ON sys_log (status);
CREATE INDEX idx_syslog_order_number ON sys_log (order_number);

create table if not exists auth (
    guid         TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    auth_name    VARCHAR(255) DEFAULT '',  -- 权限名称
    auth_url     VARCHAR(255) DEFAULT '',  -- 权限路径/接口地址
    user_id      INT DEFAULT 0,            -- 所属用户/管理员ID
    pid          INT DEFAULT 0,            -- 父级权限ID
    sort         INT DEFAULT 0,            -- 排序
    icon         VARCHAR(255) DEFAULT '',  -- 图标
    is_show      INT DEFAULT 1,            -- 是否显示(1显示;0隐藏)
    status       INT DEFAULT 1,            -- 状态(1启用;0禁用)
    create_id    INT DEFAULT 0,            -- 创建人ID
    update_id    INT DEFAULT 0,            -- 修改人ID
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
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
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_role_role_name ON role (role_name);

create table if not exists role_auth (
    auth_id  INT NOT NULL,
    role_id  BIGINT NOT NULL,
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
    last_login    INTEGER DEFAULT 0,              -- 最后登录时间戳 --
    last_ip       VARCHAR(255) DEFAULT '',        -- 最后登录 IP --
    status        INT DEFAULT 1,                  -- 状态(1 启用;0 禁用) --
    create_id     INT DEFAULT 0,                  -- 创建人 --
    update_id     INT DEFAULT 0,                  -- 修改人 --
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_admin_status ON admin (status);
CREATE INDEX idx_admin_create_id ON admin (create_id);
CREATE INDEX idx_admin_update_id ON admin (update_id);
CREATE INDEX idx_admin_last_login ON admin (last_login);

create table if not exists border (
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    side                VARCHAR(100) NOT NULL DEFAULT 'BUY' COMMENT '方向 BUY/SELL',
    order_type          VARCHAR(100) NOT NULL DEFAULT '0' COMMENT '订单类型',
    price               DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '期望价格',
    order_size          DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '期望数量',
    cost                DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '期望金额',
    fee                 DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '预估手续费',
    dealed_size         DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '成交数量',
    dealed_price        DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '成交均价',
    dealed_cost         DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '成交金额',
    dealed_fee          DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '成交手续费',
    dealed_at           DATETIME NULL COMMENT '成交完成时间',
    progress            DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '正向进度',
    reverse_progress    DECIMAL(32,16) NULL COMMENT '反向进度',
    status              VARCHAR(100) NOT NULL DEFAULT 'wait' COMMENT '订单状态',
    error_reason        TEXT COMMENT '错误原因',
    fee_asset_id        BIGINT NULL COMMENT '手续费资产 ID',
    fee_rate            DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '手续费率',
    fee_gap             DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '手续费偏差',
    price_gap           DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '价格滑点',
    profit              DECIMAL(32,16) NOT NULL DEFAULT 0 COMMENT '盈亏',
    policy_cls_name     VARCHAR(128) NOT NULL DEFAULT '' COMMENT '策略类名',
    policy_status       VARCHAR(64) NOT NULL DEFAULT 'INIT' COMMENT '策略状态',
    policy_name         VARCHAR(100) NULL COMMENT '策略名称',
    policy_set_time     DATETIME NULL COMMENT '策略设置时间',
    request_id          VARCHAR(128) NOT NULL COMMENT '请求幂等ID',
    info                JSON NOT NULL COMMENT '扩展信息',
    retry_times         INT NULL DEFAULT 0 COMMENT '重试次数',
    time_period         BIGINT NULL COMMENT '周期ID',
    wait_id             VARCHAR(128) NULL COMMENT '等待队列ID',
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
);

CREATE TABLE IF NOT EXISTS dust_orders (
    guid            TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    border_id       VARCHAR(500) NOT NULL UNIQUE,
    symbol_id       INTEGER NOT NULL DEFAULT 0,
    side            VARCHAR(100) NOT NULL DEFAULT 'BUY',
    size            NUMERIC(38, 18) NOT NULL DEFAULT 0,
    status          VARCHAR(100) NOT NULL DEFAULT 'PENDING',
    info            JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_dust_orders_status ON dust_orders(status);


CREATE TABLE IF NOT EXISTS trade_orders (
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    parent_order_id     VARCHAR(500) NOT NULL UNIQUE,
    symbol_id           INTEGER NOT NULL DEFAULT 0,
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
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_trade_orders_parent_order
    FOREIGN KEY (parent_order_id)
    REFERENCES b_orders(id)
    ON DELETE CASCADE
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_orders_parent ON trade_orders(parent_order_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_trade_orders_request_id ON trade_orders(request_id);
CREATE INDEX IF NOT EXISTS idx_trade_orders_status ON trade_orders(status);
CREATE INDEX IF NOT EXISTS idx_trade_orders_symbol_status ON trade_orders(symbol_id, status);

CREATE TABLE IF NOT EXISTS sub_orders (
    guid                TEXT PRIMARY KEY DEFAULT replace(uuid_generate_v4()::text, '-', ''),
    parent_order_id     VARCHAR(300) NOT NULL,
    symbol_id           INTEGER NOT NULL DEFAULT 0,
    exchange_id         INTEGER NOT NULL DEFAULT 0,
    api_account         VARCHAR(100) DEFAULT 'default',
    virtual_account_id  BIGINT,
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
    retry_times         INTEGER NOT NULL DEFAULT 0,
    step                INTEGER NOT NULL,
    trade_type          VARCHAR(64),
    trade_amount        NUMERIC(38, 18),
    policy_cls_name     VARCHAR(128) NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_sub_orders_parent
    FOREIGN KEY (parent_order_id)
    REFERENCES b_orders(id)
    ON DELETE CASCADE,
    CONSTRAINT fk_sub_orders_virtual_account
    FOREIGN KEY (virtual_account_id)
    REFERENCES virtual_accounts(id)
    ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS idx_sub_orders_parent ON sub_orders(parent_order_id);
CREATE INDEX IF NOT EXISTS idx_sub_orders_status ON sub_orders(status);
CREATE INDEX IF NOT EXISTS idx_sub_orders_virtual_account ON sub_orders(virtual_account_id);
CREATE INDEX IF NOT EXISTS idx_sub_orders_step ON sub_orders(step);
CREATE INDEX IF NOT EXISTS idx_sub_orders_trade_type ON sub_orders(trade_type);
CREATE INDEX IF NOT EXISTS idx_sub_orders_exchange_status ON sub_orders(exchange_id, status);

CREATE TABLE IF NOT EXISTS assets_debt_snapshots (
    id                      BIGSERIAL PRIMARY KEY,
    block_mark              VARCHAR(128) NOT NULL DEFAULT '',
    coin_name               VARCHAR(100) NOT NULL DEFAULT '',
    exchange_assets         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    vendor_assets           NUMERIC(38, 18) NOT NULL DEFAULT 0,
    exchange_futures        NUMERIC(38, 18) NOT NULL DEFAULT 0,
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
    info                    JSONB,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_assets_debt_snapshots_block ON assets_debt_snapshots(block_mark);
CREATE INDEX IF NOT EXISTS idx_assets_debt_snapshots_coin ON assets_debt_snapshots(coin_name);
CREATE INDEX IF NOT EXISTS idx_assets_debt_snapshots_block_coin ON assets_debt_snapshots(block_mark, coin_name);

CREATE TABLE IF NOT EXISTS assets_debt_daily (
    id                  BIGSERIAL PRIMARY KEY,
    daily_mark          VARCHAR(128) NOT NULL DEFAULT '',
    coin_name           VARCHAR(100) NOT NULL DEFAULT '',
    exchange_assets     NUMERIC(38, 18) NOT NULL DEFAULT 0,
    vendor_assets       NUMERIC(38, 18) NOT NULL DEFAULT 0,
    exchange_futures    NUMERIC(38, 18) NOT NULL DEFAULT 0,
    uncollected         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    uncollected_fee     NUMERIC(38, 18) NOT NULL DEFAULT 0,
    unpaid              NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_assets        NUMERIC(38, 18) NOT NULL DEFAULT 0,
    total_debts         NUMERIC(38, 18) NOT NULL DEFAULT 0,
    assets_debts        NUMERIC(38, 18) NOT NULL DEFAULT 0,
    status              VARCHAR(100) NOT NULL DEFAULT 'unconfirmed',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_assets_debt_daily_mark_coin ON assets_debt_daily(daily_mark, coin_name);
CREATE INDEX IF NOT EXISTS idx_assets_debt_daily_status ON assets_debt_daily(status);
