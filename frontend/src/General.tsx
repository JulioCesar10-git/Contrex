import { useEffect, useState, type ReactNode } from "react";
import { General as api, Inventario as inv } from "../bindings/contrex";
import type { Prod, Resumen, Tarea, Vendido } from "../bindings/contrex/models";
import { $, msg } from "./util";
import "./General.css";

const MESES = ["Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"];
const MESES_L = ["Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"];
const DIAS = ["Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"];

// ---- Fechas ----
const dos = (n: number) => String(n).padStart(2, "0");
const aISO = (a: number, m: number, d: number) => `${a}-${dos(m + 1)}-${dos(d)}`; // m: 0-11
const hoyISO = () => {
  const d = new Date();
  return aISO(d.getFullYear(), d.getMonth(), d.getDate());
};
const aMx = (iso: string) => iso.split("-").reverse().join("/"); // 2026-12-13 -> 13/12/2026

const corto = (c: number) => {
  const p = c / 100;
  return Math.abs(p) >= 1000 ? `$${(p / 1000).toFixed(1)}K` : `$${Math.round(p)}`;
};

// ---- Iconos de los títulos ----
const ICO: Record<string, ReactNode> = {
  cal: <path d="M4 6h16v14H4zM4 10h16M8 3v4M16 3v4" />,
  dinero: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M15 9.5c-.5-1-1.6-1.5-3-1.5-1.7 0-3 .8-3 2s1.3 1.7 3 2 3 .8 3 2-1.3 2-3 2c-1.4 0-2.5-.5-3-1.5M12 6v2M12 16v2" />
    </>
  ),
  tareas: <path d="M9 4h6v3H9zM7 5H5v16h14V5h-2M8 12l2 2 4-4M8 17h8" />,
  alerta: <path d="M12 3l10 18H2zM12 10v5M12 18v.5" />,
  copa: <path d="M8 4h8v5a4 4 0 0 1-8 0zM8 6H4c0 3 2 4 4 4M16 6h4c0 3-2 4-4 4M12 13v4M8 21h8M10 17h4v4h-4z" />,
  ticket: <path d="M6 2h12v20l-3-2-3 2-3-2-3 2zM9 7h6M9 11h6M9 15h4" />,
  caja: <path d="M3 7l9-4 9 4v10l-9 4-9-4zM3 7l9 4 9-4M12 11v10" />,
  sube: <path d="M3 17l6-6 4 4 8-8M15 7h6v6" />,
};
const Ico = ({ n }: { n: string }) => (
  <svg className="gi" viewBox="0 0 24 24">
    {ICO[n]}
  </svg>
);

const Titulo = ({ ico, t, extra }: { ico: string; t: string; extra?: ReactNode }) => (
  <h3>
    <Ico n={ico} />
    {t}
    {extra}
  </h3>
);

export default function General() {
  const hoy = hoyISO();
  const ahora = new Date();

  const [res, setRes] = useState<Resumen | null>(null);
  const [anio, setAnio] = useState(ahora.getFullYear()); // año de la gráfica
  const [meses, setMeses] = useState<number[]>(Array(12).fill(0));
  const [top, setTop] = useState<Vendido[]>([]);
  const [bajos, setBajos] = useState<Prod[]>([]);
  const [tareas, setTareas] = useState<Tarea[]>([]);
  const [ver, setVer] = useState({ a: ahora.getFullYear(), m: ahora.getMonth() }); // mes del calendario
  const [dia, setDia] = useState(hoy); // día elegido para la tarea nueva
  const [txt, setTxt] = useState("");
  const [err, setErr] = useState("");

  const cargarTareas = () => api.Tareas().then((r) => setTareas(r ?? []));

  // Al abrir: todo lo que no depende del año
  useEffect(() => {
    Promise.all([
      api.Hoy().then(setRes),
      api.Top().then((r) => setTop(r ?? [])),
      inv.Bajos().then((r) => setBajos(r ?? [])),
      cargarTareas(),
    ]).catch((e) => setErr(msg(e)));
  }, []);

  // La gráfica se recarga cuando cambias de año
  useEffect(() => {
    api
      .Meses(anio)
      .then((r) => setMeses(r ?? Array(12).fill(0)))
      .catch((e) => setErr(msg(e)));
  }, [anio]);

  async function agregar(e: React.FormEvent) {
    e.preventDefault();
    try {
      await api.AgregarTarea(txt, dia);
      setTxt("");
      cargarTareas();
    } catch (e) {
      setErr(msg(e));
    }
  }

  // Envuelve una acción sobre tareas: la hace y recarga la lista
  const tarea = (p: Promise<void>) => p.then(cargarTareas).catch((e) => setErr(msg(e)));

  // ---- Calendario ----
  const primero = new Date(ver.a, ver.m, 1).getDay(); // 0 = domingo
  const nDias = new Date(ver.a, ver.m + 1, 0).getDate();
  const conTarea = new Set(tareas.filter((t) => !t.hecha).map((t) => t.fecha));
  const mover = (d: number) => {
    const f = new Date(ver.a, ver.m + d, 1);
    setVer({ a: f.getFullYear(), m: f.getMonth() });
  };

  // ---- Gráfica ----
  const totalAnio = meses.reduce((a, b) => a + b, 0);
  const tope = Math.max(...meses, 1);

  const promedio = res && res.tickets > 0 ? Math.round(res.ventas / res.tickets) : 0;

  return (
    <div className="gen">
      {err && (
        <div className="gen-error" onClick={() => setErr("")}>
          {err}
        </div>
      )}

      {/* ---------- Tarjetas de hoy ---------- */}
      <section className="kpis">
        <Kpi ico="dinero" t="Ventas de hoy" v={res ? $(res.ventas) : "—"} />
        <Kpi ico="sube" t="Ganancia de hoy" v={res ? $(res.ganancia) : "—"} verde />
        <Kpi ico="ticket" t="Tickets" v={res ? String(res.tickets) : "—"} sub={res ? `${res.piezas} artículos` : ""} />
        <Kpi ico="caja" t="Ticket promedio" v={res ? $(promedio) : "—"} />
      </section>

      <section className="cols">
        {/* ---------- Columna 1: calendario y ganancias ---------- */}
        <div className="col">
          <div className="panel">
            <Titulo ico="cal" t="Calendario" />
            <div className="blanca cal">
              <div className="cal-top">
                <button onClick={() => mover(-1)}>‹</button>
                <strong>
                  {MESES_L[ver.m]} {ver.a}
                </strong>
                <button onClick={() => mover(1)}>›</button>
              </div>
              <div className="cal-grid">
                {DIAS.map((d) => (
                  <span key={d} className="cal-dia">
                    {d}
                  </span>
                ))}
                {Array.from({ length: primero }, (_, i) => (
                  <span key={"v" + i} />
                ))}
                {Array.from({ length: nDias }, (_, i) => {
                  const iso = aISO(ver.a, ver.m, i + 1);
                  const cls = [iso === hoy && "hoy", iso === dia && "sel", conTarea.has(iso) && "punto"]
                    .filter(Boolean)
                    .join(" ");
                  return (
                    <button key={iso} className={cls} onClick={() => setDia(iso)}>
                      {i + 1}
                    </button>
                  );
                })}
              </div>
            </div>
          </div>

          <div className="panel">
            <Titulo
              ico="dinero"
              t="Ganancias"
              extra={
                <span className="anio">
                  <button onClick={() => setAnio(anio - 1)}>‹</button>
                  {anio}
                  <button onClick={() => setAnio(anio + 1)}>›</button>
                </span>
              }
            />
            <div className="blanca barras">
              <p className="g-total">
                <strong>{$(totalAnio)}</strong> en {anio}
              </p>
              {meses.map((g, i) => (
                <div key={i} className={"barra-mes" + (anio === ahora.getFullYear() && i === ahora.getMonth() ? " actual" : "")}>
                  <span>{MESES[i]}</span>
                  <div className="riel">
                    <div style={{ width: `${(Math.max(g, 0) / tope) * 100}%` }} />
                  </div>
                  <em>{corto(g)}</em>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* ---------- Columna 2: tareas ---------- */}
        <div className="panel col">
          <Titulo ico="tareas" t="Tareas y recordatorios" />

          <div className="tareas">
            {tareas.length === 0 && <p className="nada">Sin pendientes. Elige un día en el calendario y agrega uno.</p>}
            {tareas.map((t) => {
              const vencida = !t.hecha && t.fecha < hoy;
              return (
                <div key={t.id} className={"blanca tarea" + (t.hecha ? " hecha" : "")}>
                  <div className="t-txt">
                    <strong>{t.texto}</strong>
                    <small className={vencida ? "vencida" : ""}>
                      {t.fecha === hoy ? "Hoy" : aMx(t.fecha)}
                      {vencida && " · vencida"}
                    </small>
                  </div>
                  <button className="t-ok" onClick={() => tarea(api.MarcarTarea(t.id, !t.hecha))}>
                    {t.hecha ? "✓ Completada" : "Completar"}
                  </button>
                  <button className="t-x" title="Borrar" onClick={() => tarea(api.BorrarTarea(t.id))}>
                    ✕
                  </button>
                </div>
              );
            })}
          </div>

          <form className="nueva" onSubmit={agregar}>
            <input
              value={txt}
              onChange={(e) => setTxt(e.target.value)}
              placeholder={`Nueva tarea para el ${dia === hoy ? "día de hoy" : aMx(dia)}`}
            />
            <button type="submit" disabled={!txt.trim()}>
              + Agregar tarea
            </button>
          </form>
        </div>

        {/* ---------- Columna 3: alertas y más vendidos ---------- */}
        <div className="col">
          <div className="panel aviso">
            <Titulo ico="alerta" t="Avisos y alertas" />
            <div className="avisos">
              {bajos.length === 0 && <div className="blanca ok">✓ Todo el inventario está en orden</div>}
              {bajos.map((p) => (
                <div key={p.id} className="blanca alerta">
                  <div className="a-top">
                    <span>Alerta: stock bajo</span>
                    <b>
                      Stock: {p.stock} pz · mín. {p.minimo}
                    </b>
                  </div>
                  <div className="a-prod">{p.nombre}</div>
                </div>
              ))}
            </div>
          </div>

          <div className="panel">
            <Titulo ico="copa" t={`Más vendidos de ${MESES_L[ahora.getMonth()].toLowerCase()}`} />
            <div className="blanca top">
              {top.length === 0 && <p className="nada">Todavía no hay ventas este mes.</p>}
              {top.map((v, i) => (
                <div key={v.id} className="top-fila">
                  <span className={"lugar l" + (i + 1)}>{i + 1}</span>
                  <span className="top-nom">{v.nombre}</span>
                  <span className="top-pz">{v.piezas} pz</span>
                  <span className="top-tot">{$(v.total)}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}

function Kpi({ ico, t, v, sub, verde }: { ico: string; t: string; v: string; sub?: string; verde?: boolean }) {
  return (
    <div className="kpi">
      <span className={"kpi-ico" + (verde ? " verde" : "")}>
        <Ico n={ico} />
      </span>
      <div>
        <small>{t}</small>
        <strong>{v}</strong>
        {sub && <em>{sub}</em>}
      </div>
    </div>
  );
}
