import { itemColors, type ItemName } from "../theme";

/** Draw an item centred at (cx, cy) in a size x size box. */
export function drawItem(ctx: CanvasRenderingContext2D, item: ItemName, cx: number, cy: number, size = 16): void {
  const c = itemColors[item];
  const r = size / 2;
  ctx.save();
  ctx.translate(cx, cy);
  ctx.fillStyle = c;
  ctx.strokeStyle = "rgba(0,0,0,0.45)";
  ctx.lineWidth = 1;
  ctx.beginPath();
  switch (item) {
    case "iron_ore":
      ctx.roundRect(-r * 0.8, -r * 0.8, r * 1.6, r * 1.6, 3);
      break;
    case "copper_ore":
      ctx.arc(0, 0, r * 0.85, 0, Math.PI * 2);
      break;
    case "coal":
      ctx.rect(-r * 0.75, -r * 0.75, r * 1.5, r * 1.5);
      break;
    case "crystal":
      ctx.moveTo(0, -r);
      ctx.lineTo(r * 0.8, 0);
      ctx.lineTo(0, r);
      ctx.lineTo(-r * 0.8, 0);
      ctx.closePath();
      break;
    case "slag":
      ctx.ellipse(0, r * 0.1, r * 0.95, r * 0.7, 0, 0, Math.PI * 2);
      break;
    case "iron_plate":
      ctx.roundRect(-r, -r * 0.45, r * 2, r * 0.9, 2);
      break;
    case "copper_wire":
      ctx.roundRect(-r, -r * 0.3, r * 2, r * 0.6, r * 0.3);
      break;
    case "gear":
      ctx.arc(0, 0, r * 0.85, 0, Math.PI * 2);
      break;
    case "circuit":
      ctx.roundRect(-r * 0.8, -r * 0.8, r * 1.6, r * 1.6, 2);
      break;
    case "lens":
      ctx.ellipse(0, 0, r * 0.95, r * 0.6, 0, 0, Math.PI * 2);
      break;
  }
  ctx.fill();
  ctx.stroke();
  // details
  ctx.strokeStyle = "rgba(0,0,0,0.5)";
  ctx.fillStyle = "rgba(0,0,0,0.5)";
  if (item === "gear") {
    ctx.beginPath();
    ctx.arc(0, 0, r * 0.3, 0, Math.PI * 2);
    ctx.fill();
    ctx.lineWidth = 2;
    ctx.setLineDash([2, 2.4]);
    ctx.beginPath();
    ctx.arc(0, 0, r * 0.85, 0, Math.PI * 2);
    ctx.stroke();
  } else if (item === "copper_wire") {
    ctx.beginPath();
    for (const x of [-r * 0.5, 0, r * 0.5]) {
      ctx.moveTo(x, -r * 0.3);
      ctx.lineTo(x, r * 0.3);
    }
    ctx.stroke();
  } else if (item === "circuit") {
    ctx.beginPath();
    ctx.moveTo(-r * 0.4, -r * 0.2);
    ctx.lineTo(r * 0.4, -r * 0.2);
    ctx.moveTo(-r * 0.4, r * 0.25);
    ctx.lineTo(r * 0.4, r * 0.25);
    ctx.stroke();
  } else if (item === "copper_ore") {
    ctx.fillStyle = "rgba(0,0,0,0.35)";
    ctx.beginPath();
    ctx.arc(r * 0.2, -r * 0.2, r * 0.22, 0, Math.PI * 2);
    ctx.fill();
  }
  ctx.restore();
}
