// fmt 格式化大数字，如 12345 → "12.3k"
export function fmt(n: number | undefined | null): string {
  if (n == null) return '0';
  if (n >= 1e6) return (n / 1e6).toFixed(1) + 'M';
  if (n >= 1e3) return (n / 1e3).toFixed(1) + 'k';
  return n.toLocaleString();
}
