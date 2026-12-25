export const qualityLabels = {
  insufficient: "样本或覆盖不足，仅展示观察值",
  no_overlap: "两期没有共有组，无法判断同条件变化",
  mix: "流量构成变化对应的降幅达到提示阈值",
  decline: "按相同权重比较，共有组完成率降低",
  mixed: "流量构成和同组变化对应的降幅均达到提示阈值",
  stable: "共有组的两项变化均未达到下降提示阈值",
};

export type Signals = {
  FirstSamples: number;
  MeanFirstMS: number;
  Streams: number;
  Missing: number;
  StreamFailures: number;
  FallbackSamples: number;
  Fallbacks: number;
  EffortSamples: number;
  EffortFlags: number;
  ToolSamples: number;
  Omitted: number;
  NameSamples: number;
  NameFlags: number;
  TokenSamples: number;
  TokenFlags: number;
};

export function points(delta: number) {
  const value = Number((100 * delta).toFixed(1));
  return (value > 0 ? "+" : "") + value + " 个百分点";
}

export function signalValues(s: Signals) {
  const count = (n: number, total: number) => (total ? n + " / " + total : "—");
  return {
    首段均值: s.FirstSamples
      ? Math.round(s.MeanFirstMS) + " ms · " + s.FirstSamples + " 条"
      : "—",
    流缺结束: count(s.Missing, s.Streams),
    流内失败或未完成: count(s.StreamFailures, s.Streams),
    协议回退: count(s.Fallbacks, s.FallbackSamples),
    工具省略: count(s.Omitted, s.ToolSamples),
    指定档位变化: count(s.EffortFlags, s.EffortSamples),
    返回标识差异: count(s.NameFlags, s.NameSamples),
    "Token 疑点": count(s.TokenFlags, s.TokenSamples),
  };
}
