import { useEffect, useImperativeHandle, useRef, type Ref, type RefObject } from "react";
import { factoryStore, useFactory } from "../store";
import { draw, isAnimating, type Overlay } from "./draw";
import { CELL, cellAt as cellAtRect } from "./layout";

export interface FloorHandle {
  /** Grid cell under a client point (accounts for CSS scaling), or null outside the floor. */
  cellAt(clientX: number, clientY: number): { x: number; y: number } | null;
  /** Ask for a redraw after changing the overlay ref. */
  invalidate(): void;
  canvas(): HTMLCanvasElement | null;
}

interface Props {
  /** Mutable overlay (hover, ghost, selected). Call the handle's invalidate() after changing it. */
  overlay?: RefObject<Overlay>;
  ref?: Ref<FloorHandle>;
  onPointerDown?: React.PointerEventHandler<HTMLCanvasElement>;
  onPointerMove?: React.PointerEventHandler<HTMLCanvasElement>;
  onPointerUp?: React.PointerEventHandler<HTMLCanvasElement>;
  onPointerLeave?: React.PointerEventHandler<HTMLCanvasElement>;
  onPointerCancel?: React.PointerEventHandler<HTMLCanvasElement>;
  onContextMenu?: React.MouseEventHandler<HTMLCanvasElement>;
}

export function Floor({ overlay, ref, onPointerMove, onPointerLeave, ...handlers }: Props) {
  const w = useFactory((s) => s.w);
  const h = useFactory((s) => s.h);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const ownOverlay = useRef<Overlay>({});
  const ov = overlay ?? ownOverlay;
  const invalidateRef = useRef<() => void>(() => {});

  useImperativeHandle(
    ref,
    () => ({
      cellAt(x, y) {
        const c = canvasRef.current;
        return c ? cellAtRect(c.getBoundingClientRect(), x, y, w, h) : null;
      },
      invalidate: () => invalidateRef.current(),
      canvas: () => canvasRef.current,
    }),
    [w, h],
  );

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    let raf = 0;
    let dpr = 0;

    const frame = () => {
      raf = 0;
      const ratio = window.devicePixelRatio || 1;
      if (ratio !== dpr) {
        dpr = ratio;
        canvas.width = Math.round(w * CELL * dpr);
        canvas.height = Math.round(h * CELL * dpr);
      }
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      const s = factoryStore.getState();
      draw(ctx, s, performance.now(), ov.current);
      if (isAnimating(s)) raf = requestAnimationFrame(frame);
    };
    const invalidate = () => {
      if (!raf) raf = requestAnimationFrame(frame);
    };
    invalidateRef.current = invalidate;
    const unsub = factoryStore.subscribe(invalidate);
    invalidate();
    // a paused floor has no loop: redraw when the pixel ratio changes (zoom, other monitor) or the canvas font arrives
    window.addEventListener("resize", invalidate);
    let gone = false;
    document.fonts?.load("10px 'JetBrains Mono'").then(() => !gone && invalidate());
    return () => {
      gone = true;
      window.removeEventListener("resize", invalidate);
      unsub();
      if (raf) cancelAnimationFrame(raf);
      invalidateRef.current = () => {};
    };
  }, [w, h, ov]);

  return (
    <canvas
      ref={canvasRef}
      className="floor-canvas"
      style={{ aspectRatio: `${w} / ${h}`, maxWidth: w * CELL }}
      onPointerMove={(e) => {
        const c = canvasRef.current;
        ov.current.hover = c ? cellAtRect(c.getBoundingClientRect(), e.clientX, e.clientY, w, h) : null;
        invalidateRef.current();
        onPointerMove?.(e);
      }}
      onPointerLeave={(e) => {
        ov.current.hover = null;
        invalidateRef.current();
        onPointerLeave?.(e);
      }}
      {...handlers}
    />
  );
}
