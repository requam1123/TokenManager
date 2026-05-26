// LoadingSkeleton 加载占位组件
export function CardSkeleton({ count = 5 }: { count?: number }) {
  return (
    <div className="grid grid-cols-2 md:grid-cols-5 gap-2 md:gap-4 mb-8">
      {Array.from({ length: count }).map((_, i) => (
        <div key={i} className="glass-card p-3 md:p-5 text-center animate-pulse">
          <div className="h-3 w-16 bg-[var(--divider)] rounded mx-auto mb-3" />
          <div className="h-6 w-20 bg-[var(--divider)] rounded mx-auto" />
        </div>
      ))}
    </div>
  );
}

export function TableSkeleton({ rows = 5, cols = 6 }: { rows?: number; cols?: number }) {
  return (
    <div className="animate-pulse">
      {Array.from({ length: rows }).map((_, r) => (
        <div key={r} className="flex gap-4 p-4 border-b border-[var(--divider)]">
          {Array.from({ length: cols }).map((_, c) => (
            <div key={c} className="flex-1 h-4 bg-[var(--divider)] rounded" />
          ))}
        </div>
      ))}
    </div>
  );
}

export function ChartSkeleton() {
  return (
    <div className="animate-pulse py-8">
      <div className="h-[200px] bg-[var(--divider)] rounded-xl" />
    </div>
  );
}
