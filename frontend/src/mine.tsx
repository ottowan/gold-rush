import { useState, useEffect, type ReactNode } from "react";
import {
  Pickaxe,
  ScanSearch,
  ShoppingCart,
  Warehouse,
  ArrowUpCircle,
  Timer,
  Coins,
  ChevronRight,
} from "lucide-react";
import {
  type Snapshot,
  type Game,
  type Send,
  reason,
  total,
  units,
} from "./model";
import { Modal } from "./main";

export function Mine({
  s,
  g,
  t,
  send,
  until,
  roster,
}: {
  s: Snapshot;
  g: Game;
  t: (k: string) => string;
  send: Send;
  until: number;
  roster: ReactNode;
}) {
  const [survey, mode] = useState(false);
  const [sell, trade] = useState<number[]>();
  const [now, tick] = useState(Date.now());
  const [focus, inspect] = useState<number>();
  useEffect(() => {
    const id = setInterval(() => tick(Date.now()), 300);
    return () => clearInterval(id);
  }, []);
  useEffect(() => {
    trade(undefined);
  }, [s.Version]);
  const p = g.Me,
    cart = units(p.Cart),
    stock = units(p.Stock),
    tools = t("tools").split("|"),
    layers = t("layers").split("|"),
    ores = t("ores").split("|");
  const mineCost = (i: number) => g.Mining[p.Tool][Math.floor(i / g.Width / 3)];
  const why = (i: number) =>
    reason(g.Cells[i], survey, cart === 4, mineCost(i), g.AP);
  const coord = (i: number) =>
    String.fromCharCode(65 + (i % g.Width)) + (1 + Math.floor(i / g.Width));
  const kind = (k: number | undefined) =>
    k === undefined
      ? t("hidden")
      : k < 0
        ? t("hazard")
        : k === 0
          ? t("empty")
          : ores[k - 1];
  function detail(i: number) {
    const c = g.Cells[i];
    return [
      coord(i),
      kind(c.Kind),
      c.Danger === undefined
        ? ""
        : t("danger") +
          " " +
          c.Danger +
          " · " +
          t("rich") +
          " " +
          (c.Rich ?? "?"),
      why(i) ? t(why(i)) : (survey ? 1 : mineCost(i)) + " AP",
    ]
      .filter(Boolean)
      .join(" · ");
  }
  function action(
    type: string,
    block: string,
    extra = "",
    click = () => send({ Type: type }),
  ) {
    const msg = !g.AP ? "turn" : block;
    return (
      <button disabled={!!msg} title={t(msg)} onClick={click}>
        {type === "EXTRACT" ? (
          <Warehouse />
        ) : type === "SELL" ? (
          <Coins />
        ) : type === "END_TURN" ? (
          <ChevronRight />
        ) : (
          <ArrowUpCircle />
        )}
        <span>
          {t(type)} {extra}
          <small>
            {type === "END_TURN" ? "0" : "1"} AP {msg && "· " + t(msg)}
          </small>
        </span>
      </button>
    );
  }
  const next = g.Costs[p.Tool + 1];
  const latest = g.Log.at(-1);
  const summary = (e: Game["Log"][number]) =>
    [
      s.Seats[e.Seat].Name,
      t(e.Type),
      ["MINE", "SURVEY"].includes(e.Type) ? coord(e.Row * g.Width + e.Col) : "",
      e.Type === "MINE" ? kind(e.Kind) : "",
      e.Lost ? t("lost") + " " + e.Lost : "",
    ]
      .filter(Boolean)
      .join(" ");
  return (
    <main className="play">
      <div className="bar">
        <b>
          {t("round")} {g.Round}/8
        </b>
        <span>
          {g.AP ? t("your") : g.Active + 1 + " · " + s.Seats[g.Active].Name}
        </span>
        <strong>{g.AP} AP</strong>
        <span>
          <Timer />
          {s.Mode === "solo"
            ? "∞"
            : Math.max(0, Math.ceil((until - now) / 1000)) + "s"}
        </span>
        <b>{p.Cash} G</b>
      </div>
      {g.Round === 8 && <div className="warn">⚠ {t("last")}</div>}
      <section className="board panel">
        <div className="flex gap-2">
          <button
            className={!survey ? "gold grow" : "grow"}
            onClick={() => mode(false)}
          >
            <Pickaxe />
            {t("MINE")} · 1–2 AP
          </button>
          <button
            className={survey ? "gold grow" : "grow"}
            onClick={() => mode(true)}
          >
            <ScanSearch />
            {t("SURVEY")} · 1 AP
          </button>
        </div>
        <div className="legend">
          <span>⚠ {t("danger")}</span> <em>◆ {t("rich")}</em>
        </div>
        <div className="mobileEvent" role="status">
          {latest ? summary(latest) : t(survey ? "survey" : "blocked")}
        </div>
        <div className="scroll">
          <div style={{ minWidth: g.Width * 48 - 4 }}>
            {layers.map((l, d) => (
              <section className={"layer d" + d} key={d}>
                <h4>
                  {l} · {tools[d]}{" "}
                  {g.Mining[p.Tool][d]
                    ? " · " + g.Mining[p.Tool][d] + " AP"
                    : " · " + t("depth")}
                </h4>
                <div
                  className="grid gap-1"
                  style={{ gridTemplateColumns: "repeat(" + g.Width + ",1fr)" }}
                >
                  {g.Cells.slice(d * 3 * g.Width, (d + 1) * 3 * g.Width).map(
                    (c, k) => {
                      const i = k + d * 3 * g.Width,
                        ok = !why(i);
                      return (
                        <button
                          key={i}
                          className={
                            "tile " +
                            (c.Kind === undefined
                              ? "rock"
                              : c.Kind === -1
                                ? "cave"
                                : "open") +
                            (ok ? " legal" : "")
                          }
                          title={detail(i)}
                          aria-label={detail(i)}
                          aria-disabled={!ok}
                          onFocus={() => inspect(i)}
                          onMouseEnter={() => inspect(i)}
                          onClick={(e) => {
                            inspect(i);
                            if (ok && e.detail < 2)
                              send({
                                Type: survey ? "SURVEY" : "MINE",
                                Row: Math.floor(i / g.Width),
                                Col: i % g.Width,
                              });
                          }}
                        >
                          {c.Kind === undefined ? (
                            ok ? (
                              <Pickaxe />
                            ) : null
                          ) : c.Kind === -1 ? (
                            "✖"
                          ) : (
                            <>
                              <span>⚠{c.Danger}</span>
                              <em>◆{c.Rich ?? "?"}</em>
                              {!!c.Kind && <i className={"gem o" + c.Kind} />}
                            </>
                          )}
                        </button>
                      );
                    },
                  )}
                </div>
              </section>
            ))}
          </div>
        </div>
        <small className="detail">
          {focus === undefined
            ? t(survey ? "survey" : "blocked")
            : detail(focus)}
        </small>
      </section>
      <aside className="left">
        <section className="panel">{roster}</section>
        <section className="panel gear">
          <h3>
            <Pickaxe />
            {tools[p.Tool]}
          </h3>
          {tools.map((tool, i) => (
            <small key={i}>
              {tool} · {layers[i]} {i ? g.Costs[i] + " G" : ""}{" "}
              {i === 2 ? " · " + layers[1] + " 1 AP" : ""}
            </small>
          ))}
          {action(
            "UPGRADE_PICKAXE",
            !next ? "max" : next > p.Cash ? "funds" : "",
            next ? next + " G" : "",
          )}
        </section>
      </aside>
      <aside className="right">
        <section className="panel cargo">
          <h3>
            <ShoppingCart />
            {t("cart")} {cart}/4
          </h3>
          <div className="line">
            <span>{t("SELL")} · G</span>
            <ShoppingCart aria-label={t("cart")} />
            <Warehouse aria-label={t("stock")} />
          </div>
          {ores.map((o, i) => (
            <div className="line" key={i}>
              <span>
                <i className={"gem o" + (i + 1)} />
                {o} <small>{g.Prices[i]} G</small>
              </span>
              <b>{p.Cart[i]}</b>
              <b>{p.Stock[i]}</b>
            </div>
          ))}
          <small>
            {t("stock")} · {total(p.Stock, g.Prices)} G
          </small>
          <div className="flex gap-1">
            {action("EXTRACT", cart ? "" : "emptyCart")}
            {action("SELL", stock ? "" : "emptyStock", "", () =>
              trade([...p.Stock]),
            )}
          </div>
          <div className="end">{action("END_TURN", "")}</div>
        </section>
        <section className="panel log">
          <h3>{t("log")}</h3>
          <div aria-live="polite">
            {[...g.Log].reverse().map((e, i) => (
              <p key={i}>{summary(e)}</p>
            ))}
          </div>
        </section>
      </aside>
      {sell && (
        <Modal label={t("close")} close={() => trade(undefined)}>
          <h2>{t("SELL")} · 1 AP</h2>
          {ores.map((o, i) => (
            <label className="sale" key={i}>
              {o} · {g.Prices[i]} G ×
              <select
                value={sell[i]}
                onChange={(e) =>
                  trade(sell.map((n, j) => (j === i ? +e.target.value : n)))
                }
              >
                {Array.from({ length: p.Stock[i] + 1 }, (_, j) => (
                  <option key={j}>{j}</option>
                ))}
              </select>{" "}
              / {p.Stock[i]}
            </label>
          ))}
          <div className="flex gap-2">
            <button onClick={() => trade([...p.Stock])}>{t("all")}</button>
            <button
              className="gold grow"
              disabled={!units(sell) || !g.AP}
              onClick={() => {
                send({ Type: "SELL", Amounts: sell });
                trade(undefined);
              }}
            >
              {t("SELL")} +{total(sell, g.Prices)} G
            </button>
          </div>
        </Modal>
      )}
    </main>
  );
}
