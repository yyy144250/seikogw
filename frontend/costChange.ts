export type Totals = {
  Requests: number;
  Priced: number;
  Subscription: number;
  Cost: number;
};
export function amount(cost: number, signed = false) {
  const value = Math.abs(cost) < 1e-10 ? 0 : cost;
  return (
    (value < 0 ? "−" : signed && value > 0 ? "+" : "") +
    "$" +
    Math.abs(value).toLocaleString("en-US", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 8,
    })
  );
}
export function subtotal(t: Totals) {
  return t.Priced ? amount(t.Cost) : t.Requests ? "无计价" : "无请求";
}
export function daysAgo(n: number, now = Date.now()) {
  return new Date(now - n * 86400000).toISOString().slice(0, 10);
}
