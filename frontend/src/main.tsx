import React, { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  BookOpen,
  Pickaxe,
  Users,
  DoorOpen,
  Bot,
  Copy,
  Globe,
  Mountain,
  Star,
  X,
} from "lucide-react";
import { words, type Snapshot, type Send } from "./model";
import { Mine } from "./mine";
import "@fontsource/kanit/thai-400.css";
import "@fontsource/kanit/latin-400.css";
import "@fontsource/rye/latin-400.css";
import "./style.css";

type Auth = { Code: string; Token: string };
function App() {
  const [en, language] = useState(localStorage.lang === "en");
  const t = (key: string) => words[key]?.[+en] ?? key;
  const [auth, login] = useState<Auth | null>(() =>
    JSON.parse(sessionStorage.miner || "null"),
  );
  const [snap, update] = useState<Snapshot>();
  const [final, finish] = useState<Snapshot>();
  const [status, setStatus] = useState(auth ? "loading" : "");
  const [notice, toast] = useState("");
  const [rules, help] = useState(false);
  const [pending, busy] = useState(false);
  const [name, setName] = useState("");
  const [code, setCode] = useState("");
  const [bots, setBots] = useState(1);
  const socket = useRef<WebSocket | null>(null);
  const intent = useRef("");
  const accepted = useRef(false);
  const [until, deadline] = useState(0);
  function home() {
    delete sessionStorage.miner;
    login(null);
    update(undefined);
    finish(undefined);
    busy(false);
    intent.current = "";
    setStatus("");
  }
  useEffect(() => {
    document.documentElement.lang = en ? "en" : "th";
    localStorage.lang = document.documentElement.lang;
  }, [en]);
  useEffect(() => {
    if (notice) {
      const id = setTimeout(() => toast(""), 3200);
      return () => clearTimeout(id);
    }
  }, [notice]);
  useEffect(() => {
    if (!auth) return;
    let stopped = false,
      id = 0;
    function connect() {
      const ws = new WebSocket(
        (location.protocol === "https:" ? "wss://" : "ws://") +
          location.host +
          "/ws",
      );
      socket.current = ws;
      ws.onopen = () => ws.send(JSON.stringify(auth));
      ws.onmessage = (e) => {
        if (stopped) return;
        const s = JSON.parse(e.data);
        if (s.Error === "session" || s.Error === "missing") {
          stopped = true;
          home();
          toast(s.Error);
          return;
        }
        if (s.Error) {
          toast(s.Error);
          intent.current = "";
          busy(false);
          return;
        }
        if (s.RequestID) {
          accepted.current = true;
          if (intent.current === "LEAVE") {
            stopped = true;
            home();
          }
          if (intent.current === "REMATCH") finish(undefined);
          return;
        }
        if (!s.Seats) return;
        if (s.Game?.Results) finish(s);
        update(s);
        deadline(Date.now() + s.Remaining);
        setStatus("");
        if (accepted.current) {
          intent.current = "";
          busy(false);
          accepted.current = false;
        }
      };
      ws.onclose = () => {
        if (!stopped) {
          intent.current = "";
          busy(false);
          setStatus("retry");
          id = window.setTimeout(connect, 1500);
        }
      };
    }
    connect();
    return () => {
      stopped = true;
      clearTimeout(id);
      socket.current?.close();
    };
  }, [auth]);
  async function enter(Mode: string) {
    if (status) return;
    setStatus("loading");
    try {
      const r = await fetch(
        "/api/rooms" +
          (Mode === "join"
            ? "/" + encodeURIComponent(code.trim()) + "/join"
            : ""),
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            Mode,
            Name:
              name.trim() || "Miner " + Math.floor(Math.random() * 900 + 100),
            Bots: Mode === "ai" ? bots : 0,
          }),
          signal: AbortSignal.timeout(8000),
        },
      );
      const a = await r.json();
      if (!r.ok) {
        toast(a.Error);
        setStatus("");
        return;
      }
      sessionStorage.miner = JSON.stringify(a);
      login(a);
    } catch {
      toast("disconnected");
      setStatus("");
    }
  }
  const send: Send = (Action, Seconds = 0) => {
    const ws = socket.current;
    if (intent.current || !snap || status || ws?.readyState !== 1) return;
    accepted.current = false;
    intent.current = Action.Type;
    busy(true);
    ws.send(
      JSON.stringify({
        RequestID: Array.from(crypto.getRandomValues(new Uint32Array(4))).join(
          "-",
        ),
        ExpectedVersion: snap.Version,
        Action,
        Seconds,
      }),
    );
  };
  const s = final || snap;
  const canStart =
    s && s.Seats.length >= 2 && s.Seats.every((x) => x.Ready && x.Online);
  const roster = s?.Seats.map((p, i) => (
    <div className={"seat " + (s.Game?.Active === i ? "active" : "")} key={i}>
      <span>
        {s.Game?.Active === i ? "▶" : p.Online ? "●" : "○"} {p.Name}{" "}
        {i === s.You && "(" + t("you") + ")"}{" "}
        {p.Bot ? "AI" : !s.Game && i === 0 ? "★" : ""}
      </span>
      <small>
        {!p.Online
          ? t("offline")
          : s.Game
            ? t("tools").split("|")[s.Game.Tools[i]]
            : t(p.Ready ? "READY" : "wait")}
      </small>
    </div>
  ));
  return (
    <>
      <header>
        <div className="brand">
          <Pickaxe /> Gold Rush
        </div>
        <div className="flex gap-2">
          <button onClick={() => help(true)}>
            <BookOpen />
            {t("rules")}
          </button>
          <button onClick={() => language(!en)}>
            <Globe />
            {en ? "TH" : "EN"}
          </button>
        </div>
      </header>
      {!s ? (
        <main className="home">
          <div className="poster">
            <div className="ornament">
              ✦ <Mountain size={46} /> ✦
            </div>
            <h1>Gold Rush</h1>
            <h2>DEEP FRONTIER</h2>
          </div>
          <fieldset disabled={!!status} className="panel menu">
            <label>
              {t("name")}
              <input
                placeholder="Miner"
                value={name}
                maxLength={20}
                onChange={(e) => setName(e.target.value)}
              />
            </label>
            <button className="gold" onClick={() => enter("solo")}>
              <Pickaxe />
              {t("solo")}
            </button>
            <div className="flex gap-2">
              <button className="grow" onClick={() => enter("ai")}>
                <Bot />
                {t("ai")}
              </button>
              <select
                aria-label="AI"
                value={bots}
                onChange={(e) => setBots(+e.target.value)}
              >
                {[1, 2, 3, 4].map((x) => (
                  <option key={x} value={x}>
                    {x} AI
                  </option>
                ))}
              </select>
            </div>
            <hr />
            <button onClick={() => enter("online")}>
              <Users />
              {t("online")} · 2–5
            </button>
            <div className="flex gap-2">
              <input
                aria-label={t("code")}
                value={code}
                maxLength={6}
                placeholder={t("code")}
                onChange={(e) => setCode(e.target.value.toUpperCase())}
              />
              <button
                disabled={!/^[A-Z2-9]{6}$/.test(code)}
                onClick={() => enter("join")}
              >
                <DoorOpen />
                {t("join")}
              </button>
            </div>
            <small>{t("notice")}</small>
          </fieldset>
        </main>
      ) : (
        <fieldset className="session" disabled={pending || !!status}>
          {s.Game?.Results ? (
            <section className="panel center">
              <h2>✦ {t("over")} ✦</h2>
              {s.Game.Results.map((r) => (
                <article key={r.Seat}>
                  <h3>
                    {s.Seats.length > 1 ? "#" + r.Rank + " " : ""}
                    {s.Seats[r.Seat].Name} · {t("score")} {r.Score}
                  </h3>
                  <div>
                    {t("cash")} {r.Cash} + ½ {t("stock")} {r.StockPoints} + ½{" "}
                    {t("tool")} {r.ToolPoints}
                  </div>
                  <small>
                    {t("mined")} {r.Mined} · {t("hits")} {r.Hits} · {t("used")}{" "}
                    {r.Used}
                  </small>
                </article>
              ))}
              <button
                className="gold"
                onClick={() =>
                  snap?.Game ? send({ Type: "REMATCH" }) : finish(undefined)
                }
              >
                {t("REMATCH")}
              </button>
              <button onClick={() => send({ Type: "LEAVE" })}>
                {t("home")}
              </button>
            </section>
          ) : !s.Game ? (
            <section className="panel center">
              <small>{t("code")}</small>
              <button
                className="code"
                onClick={async () => {
                  try {
                    await navigator.clipboard.writeText(s.Code);
                    toast("copied");
                  } catch {
                    window.prompt(t("copy"), s.Code);
                  }
                }}
              >
                <Copy />
                {s.Code}
              </button>
              {roster}
              <label>
                {t("timer")}{" "}
                <select
                  disabled={s.You !== 0}
                  value={s.Seconds}
                  onChange={(e) => send({ Type: "TIMER" }, +e.target.value)}
                >
                  {[30, 60, 90, 120].map((x) => (
                    <option key={x}>{x}</option>
                  ))}
                </select>
              </label>
              <button onClick={() => send({ Type: "READY" })}>
                {t(s.Seats[s.You].Ready ? "undo" : "READY")}
              </button>
              {s.You === 0 && (
                <button
                  className="gold"
                  disabled={!canStart}
                  onClick={() => send({ Type: "START" })}
                >
                  <Star />
                  {t("START")}
                </button>
              )}
              {!canStart && <small>{t("ready")}</small>}
              <button onClick={() => send({ Type: "LEAVE" })}>
                {t("leave")}
              </button>
              <small>{t("notice")}</small>
            </section>
          ) : (
            <Mine
              s={s}
              g={s.Game}
              t={t}
              send={send}
              until={until}
              roster={roster}
            />
          )}
        </fieldset>
      )}
      {rules && (
        <Modal close={() => help(false)} label={t("close")}>
          <h2>{t("rules")}</h2>
          {t("guide")
            .split("|")
            .map((x) => (
              <p key={x}>{x}</p>
            ))}
          <small>{t("notice")}</small>
        </Modal>
      )}
      {(notice || status) && (
        <div className="toast" role="status">
          {t(status || notice)}{" "}
          {status === "retry" && <button onClick={home}>{t("home")}</button>}
        </div>
      )}
    </>
  );
}
export function Modal({
  close,
  children,
  label,
}: {
  close: () => void;
  children: React.ReactNode;
  label: string;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    ref.current?.showModal();
  }, []);
  return (
    <dialog className="panel" ref={ref} onCancel={close}>
      <button className="float-right" aria-label={label} onClick={close}>
        <X />
      </button>
      {children}
    </dialog>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
