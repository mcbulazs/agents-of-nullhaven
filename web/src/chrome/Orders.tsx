import { useFactory } from "../store";
import { orderCard } from "./model";

export function Orders() {
  const orders = useFactory((s) => s.orders);
  const cards = orders.map(orderCard);
  return (
    <>
      <div className="side-label orders-label">ORDERS</div>
      {cards.length === 0 && <div className="side-empty">no orders yet</div>}
      {cards.map((c) => (
        <div className={"order" + (c.ready ? " ready" : "")} key={c.id}>
          <div className="order-head">
            <span className="order-title">{c.title}</span>
            <span className="order-turns">{c.turns}</span>
          </div>
          <div className="order-bar">
            <i style={{ width: `${c.frac * 100}%` }} />
          </div>
          <div className="order-foot">
            <span>{c.progress}</span>
            <span className="order-reward">{c.reward}</span>
          </div>
        </div>
      ))}
    </>
  );
}
