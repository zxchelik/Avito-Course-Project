-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS delivery (
    id              BIGSERIAL PRIMARY KEY,
    courier_id      BIGINT NOT NULL,
    order_id        VARCHAR(255) NOT NULL,
    assigned_at     TIMESTAMP NOT NULL DEFAULT NOW(),
    deadline        TIMESTAMP NOT NULL
);

ALTER TABLE couriers
    ADD COLUMN IF NOT EXISTS transport_type TEXT NOT NULL DEFAULT 'on_foot';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE couriers
DROP
COLUMN IF EXISTS transport_type;

DROP TABLE IF EXISTS delivery;
-- +goose StatementEnd
