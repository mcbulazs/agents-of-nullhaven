import { useEffect, useRef } from "react";
import { drawItem } from "../floor/items";
import type { ItemName } from "../proto";

export function ItemIcon({ item, size = 20 }: { item: ItemName; size?: number }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = ref.current;
    const ctx = c?.getContext("2d");
    if (!c || !ctx) return;
    const dpr = window.devicePixelRatio || 1;
    c.width = Math.round(size * dpr);
    c.height = Math.round(size * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, size, size);
    drawItem(ctx, item, size / 2, size / 2, size - 2);
  }, [item, size]);
  return <canvas ref={ref} className="item-icon" style={{ width: size, height: size }} width={size} height={size} />;
}
