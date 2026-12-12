-- +goose Up
CREATE SCHEMA IF NOT EXISTS catalog;

CREATE TABLE catalog.products (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name varchar NOT NULL CHECK (name != ''),
  description varchar,
  category varchar NOT NULL,
  price bigint NOT NULL CHECK (price > 0),
  stock int NOT NULL CHECK (stock >= 0) DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()  
);

-- +goose Down
DROP TABLE IF EXISTS catalog.products;
DROP SCHEMA IF EXISTS catalog;
