export interface StockTicker {
  ticker: string;
  target_from: number;
  target_to: number;
  company: string;
  brokerage: string;
  rating_from: string;
  rating_to: string;
  time: Date;
}
