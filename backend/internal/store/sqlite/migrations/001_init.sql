CREATE TABLE categories (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    NOT NULL UNIQUE,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE menu_items (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id INTEGER NOT NULL REFERENCES categories(id),
    name        TEXT    NOT NULL UNIQUE,
    price       INTEGER NOT NULL CHECK (price >= 0),
    available   INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE dining_tables (
    id    INTEGER PRIMARY KEY AUTOINCREMENT,
    name  TEXT    NOT NULL UNIQUE,
    zone  TEXT    NOT NULL DEFAULT '',
    seats INTEGER NOT NULL CHECK (seats > 0),
    state TEXT    NOT NULL DEFAULT 'free' CHECK (state IN ('free', 'reserved', 'cleaning'))
);

CREATE TABLE orders (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    order_date     TEXT    NOT NULL,
    seq            INTEGER NOT NULL,
    type           TEXT    NOT NULL CHECK (type IN ('dine_in', 'takeout')),
    table_id       INTEGER REFERENCES dining_tables(id),
    guests         INTEGER NOT NULL DEFAULT 0,
    status         TEXT    NOT NULL CHECK (status IN ('open', 'paid', 'cancelled')),
    note           TEXT    NOT NULL DEFAULT '',
    subtotal       INTEGER NOT NULL DEFAULT 0,
    discount       INTEGER NOT NULL DEFAULT 0,
    total          INTEGER NOT NULL DEFAULT 0,
    payment_method TEXT    NOT NULL DEFAULT '',
    received       INTEGER NOT NULL DEFAULT 0,
    change_due     INTEGER NOT NULL DEFAULT 0,
    created_at     INTEGER NOT NULL,
    closed_at      INTEGER,
    paid_date      TEXT    NOT NULL DEFAULT '',
    paid_hour      INTEGER NOT NULL DEFAULT 0,
    UNIQUE (order_date, seq)
);

-- 部分唯一索引:由資料庫保證「一張桌子同時只能有一張未結帳訂單」。
-- 程式裡雖然也檢查過,但這是最後一道防線。
CREATE UNIQUE INDEX ux_orders_open_table ON orders (table_id)
    WHERE status = 'open' AND table_id IS NOT NULL;

CREATE INDEX idx_orders_paid ON orders (status, paid_date);

CREATE TABLE order_items (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id     INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    menu_item_id INTEGER NOT NULL REFERENCES menu_items(id),
    name         TEXT    NOT NULL,
    category     TEXT    NOT NULL,
    unit_price   INTEGER NOT NULL,
    qty          INTEGER NOT NULL CHECK (qty > 0),
    note         TEXT    NOT NULL DEFAULT '',
    status       TEXT    NOT NULL,
    created_at   INTEGER NOT NULL
);

CREATE INDEX idx_order_items_order ON order_items (order_id);
CREATE INDEX idx_order_items_status ON order_items (status);
