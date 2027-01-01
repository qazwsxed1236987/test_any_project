-- 會員集點。
-- 只收手機號碼與稱呼。點數餘額不另外存一欄,由 point_entries 加總得到:
-- 同一件事只存一份,「餘額」和「紀錄」才不會對不起來。
CREATE TABLE members (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    phone      TEXT    NOT NULL UNIQUE,
    name       TEXT    NOT NULL,
    created_at INTEGER NOT NULL
);

-- 每次點數增減記一筆,只新增、不修改,才查得出點數怎麼來的。
-- 刪除會員時紀錄一起刪掉(CASCADE),不留下個資。
CREATE TABLE point_entries (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    member_id  INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    order_id   INTEGER REFERENCES orders(id),
    user_id    INTEGER REFERENCES users(id),
    kind       TEXT    NOT NULL CHECK (kind IN ('earn', 'redeem', 'adjust')),
    points     INTEGER NOT NULL CHECK (points <> 0),
    reason     TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX idx_point_entries_member ON point_entries (member_id);

-- 由資料庫保證「同一張訂單最多給點一次、折抵一次」。
-- 程式裡雖然也檢查過,但這是最後一道防線。
CREATE UNIQUE INDEX ux_point_entries_order ON point_entries (order_id, kind)
    WHERE order_id IS NOT NULL;

-- 集點方案全店只有一份,CHECK (id = 1) 讓第二列寫不進來。
CREATE TABLE loyalty_rules (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    earning         INTEGER NOT NULL,
    redeeming       INTEGER NOT NULL,
    spend_per_point INTEGER NOT NULL CHECK (spend_per_point > 0),
    redeem_points   INTEGER NOT NULL CHECK (redeem_points > 0),
    redeem_amount   INTEGER NOT NULL CHECK (redeem_amount > 0)
);

-- 預設:每滿 20 元得 1 點,1 點折 1 元。
INSERT INTO loyalty_rules (id, earning, redeeming, spend_per_point, redeem_points, redeem_amount)
VALUES (1, 1, 1, 20, 1, 1);

-- 結帳當下的點數存成快照,之後改集點方案或刪除會員,都不影響舊訂單與報表。
-- points_balance 是結帳後剩餘的點數,NULL 代表這張訂單沒有會員。
ALTER TABLE orders ADD COLUMN member_id INTEGER REFERENCES members(id) ON DELETE SET NULL;
ALTER TABLE orders ADD COLUMN points_used INTEGER NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN points_discount INTEGER NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN points_earned INTEGER NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN points_balance INTEGER;
