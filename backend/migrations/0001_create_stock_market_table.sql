CREATE TABLE stock_market (
  ticker VARCHAR(5) PRIMARY KEY NOT NULL,
  target_from FLOAT NOT NULL,
  target_to FLOAT NOT NULL,
  company VARCHAR(100) NOT NULL,
  brokerage STRING NULL,
  rating_from VARCHAR(20),
  rating_to VARCHAR(20),
  time TIMESTAMP NOT NULL,

  INDEX index_ticker (ticker)
);
