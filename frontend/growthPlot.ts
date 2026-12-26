import type { GrowthPoint } from "./sessionGrowth";

export const parts = [
  "Instructions",
  "Tools",
  "Messages",
  "Results",
  "Other",
] as const;
export type Metric = "json" | "input";

function displayUnit(peak: number, metric: Metric) {
  if (metric === "input") return { scale: 1, unit: "Token" };
  if (peak >= 1024 ** 2) return { scale: 1024 ** 2, unit: "MiB" };
  if (peak >= 1024) return { scale: 1024, unit: "KiB" };
  return { scale: 1, unit: "字节" };
}

export function growthPlot(points: GrowthPoint[], metric: Metric) {
  const json = metric === "json";
  const values = points.map((p) => (json ? p.Shape?.Total : p.Input) ?? null);
  const peak = Math.max(0, ...values.map((value) => value ?? 0));
  // 仅缩放刻度标签。柱高和提示始终使用原始计量值。
  const { scale, unit } = displayUnit(peak, metric);
  const target = Math.max(peak / scale / 4, scale === 1 ? 1 : 0.25);
  const base = 10 ** Math.floor(Math.log10(target));
  const step = Math.ceil(target / base) * base;
  const count = Math.max(1, Math.ceil(peak / (step * scale)));
  const ceiling = count * step * scale;
  const ticks = Array.from({ length: count + 1 }, (_, i) =>
    (i * step).toLocaleString("zh-CN", {
      notation: peak >= 100000 && !json ? "compact" : "standard",
      maximumFractionDigits: 2,
    }),
  );

  const gap = json ? "未记录" : "未上报";
  const columns = points.map((point, i) => {
    const value = values[i];
    return {
      point,
      value,
      height: value === null ? null : (value / ceiling) * 100,
      label:
        value === null
          ? gap
          : value.toLocaleString("zh-CN") + (json ? " 字节" : " Token"),
    };
  });
  return { columns, ticks, unit, gap };
}

// 窄窗口只抽稀横轴文字，保留首尾序号及所有可选的请求。
export function indexTicks(count: number, width: number, digits: number) {
  if (!count) return [];
  if (count === 1) return [0];
  const stride = Math.ceil(((digits * 8 + 10) * count) / Math.max(width, 1));
  const intervals = Math.max(1, Math.floor((count - 1) / stride));
  return Array.from({ length: intervals + 1 }, (_, i) =>
    Math.round((i * (count - 1)) / intervals),
  );
}

export function moveColumn(key: string, index: number, count: number) {
  if (!count) return;
  switch (key) {
    case "ArrowLeft":
      return Math.max(index - 1, 0);
    case "ArrowRight":
      return Math.min(index + 1, count - 1);
    case "Home":
      return 0;
    case "End":
      return count - 1;
  }
}
