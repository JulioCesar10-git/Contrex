import { useEffect, useState } from "react";
import { Reportes as api, Sesion as ses, Ventas as vts } from "../bindings/contrex";
import type { RAnalisis, RCorte, RCorteForm, RMov, Usr } from "../bindings/contrex/models";
import { $, aCent, msg } from "./util";
import "./Inventario.css"; // botones y ventanas (.pv-*)
import "./Ventas.css"; // kpis, menú de exportar y confirmación (.vt-*)
import "./Reportes.css";

// ---- Fechas ----
const dos = (n: number) => String(n).padStart(2, "0");
const iso = (d: Date) => `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}`;
const aMx = (s: string) => s.slice(0, 10).split("-").reverse().join("/");
const DSEM = ["Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"];
const diaCorto = (s: string) => `${DSEM[new Date(s + "T12:00").getDay()]} ${Number(s.slice(8, 10))}`;

// Atajos de periodo: [texto, desde, hasta]
function atajos(): [string, string, string][] {
  const h = new Date();
  const y = h.getFullYear(), m = h.getMonth();
  const hace7 = new Date(h);
  hace7.setDate(h.getDate() - 6);
  return [
    ["Hoy", iso(h), iso(h)],
    ["7 días", iso(hace7), iso(h)],
    ["Este mes", iso(new Date(y, m, 1)), iso(h)],
    ["Mes pasado", iso(new Date(y, m - 1, 1)), iso(new Date(y, m, 0))],
    ["Este año", iso(new Date(y, 0, 1)), iso(h)],
  ];
}

const pct = (a: number, b: number) => (b > 0 ? (a * 100) / b : 0);

export default function Reportes() {
  const [tab, setTab] = useState<"an" | "corte">("an");

  return (
    <div className="pv rp">
      <div className="rp-top">
        <div className="rp-tabs">
          <button className={tab === "an" ? "on" : ""} onClick={() => setTab("an")}>
            <svg viewBox="0 0 24 24">
              <path d="M3 3v18h18M7 15l4-4 3 3 6-7" />
            </svg>
            Análisis
          </button>
          <button className={tab === "corte" ? "on" : ""} onClick={() => setTab("corte")}>
            <svg viewBox="0 0 24 24">
              <rect x="2" y="6" width="20" height="12" rx="2" />
              <circle cx="12" cy="12" r="2.5" />
            </svg>
            Corte de caja
          </button>
        </div>
      </div>
      {tab === "an" ? <Analisis /> : <Corte />}
    </div>
  );
}

// ================================ Análisis ================================
function Analisis() {
  const at = atajos();
  const [desde, setDesde] = useState(at[2][1]); // "Este mes" al entrar
  const [hasta, setHasta] = useState(at[2][2]);
  const [a, setA] = useState<RAnalisis | null>(null);
  const [menu, setMenu] = useState(false);
  const [archivo, setArchivo] = useState("");
  const [err, setErr] = useState("");

  useEffect(() => {
    setErr("");
    api
      .Analisis(desde, hasta)
      .then(setA)
      .catch((e) => setErr(msg(e)));
  }, [desde, hasta]);

  async function exportar(f: string) {
    setMenu(false);
    try {
      setArchivo(await api.Exportar(desde, hasta, f));
    } catch (e) {
      setErr(msg(e));
    }
  }

  const dias = a?.dias ?? [];
  const horas = a?.horas ?? [];
  const cats = a?.categorias ?? [];
  const cajs = a?.cajeros ?? [];
  const dorm = a?.dormidos ?? [];
  const total = a?.total ?? 0;
  const tks = a?.tickets ?? 0;

  const maxDia = Math.max(1, ...dias.map((d) => d.total));
  const mejor = dias.reduce((m, d) => (d.total > (m?.total ?? -1) ? d : m), dias[0]);
  const maxHora = Math.max(1, ...horas.map((h) => h.tickets));
  const pico = horas.find((h) => h.tickets === maxHora && h.tickets > 0);
  const maxCat = Math.max(1, ...cats.map((c) => c.total));
  const detenido = dorm.reduce((s, d) => s + d.valor, 0);
  const pEfe = pct(a?.efectivo ?? 0, total);

  return (
    <>
      <div className="rp-barra">
        <div className="rp-chips">
          {at.map(([t, d, h]) => (
            <button
              key={t}
              className={"pv-chip" + (d === desde && h === hasta ? " on" : "")}
              onClick={() => {
                setDesde(d);
                setHasta(h);
              }}
            >
              {t}
            </button>
          ))}
        </div>
        <div className="vt-rango">
          <input type="date" value={desde} max={hasta} onChange={(e) => e.target.value && setDesde(e.target.value)} />
          <span>al</span>
          <input type="date" value={hasta} min={desde} onChange={(e) => e.target.value && setHasta(e.target.value)} />
        </div>
        <div className="vt-exportar">
          <button className="pv-btn" onClick={() => setMenu(!menu)} disabled={!tks}>
            <svg viewBox="0 0 24 24">
              <path d="M12 3v12M7 10l5 5 5-5M4 20h16" />
            </svg>
            Exportar
          </button>
          {menu && (
            <div className="vt-menu">
              <b>Exportar análisis</b>
              <button onClick={() => exportar("word")}>
                <span className="vt-tipo w">W</span> Word <small>.docx</small>
              </button>
              <button onClick={() => exportar("pdf")}>
                <span className="vt-tipo p">PDF</span> PDF <small>.pdf</small>
              </button>
              <button onClick={() => exportar("excel")}>
                <span className="vt-tipo x">X</span> Excel <small>.xlsx</small>
              </button>
            </div>
          )}
        </div>
      </div>

      {archivo && (
        <div className="vt-guardado">
          <span>
            ✓ Reporte guardado en <code>{archivo}</code>
          </span>
          <button onClick={() => vts.Abrir(archivo).catch((e) => setErr(msg(e)))}>Abrir</button>
          <button className="x" onClick={() => setArchivo("")}>
            ✕
          </button>
        </div>
      )}
      {err && <p className="pv-error">{err}</p>}

      <div className="rp-panel">
        <div className="rp-kpis">
          <div className="vt-kpi fuerte">
            <small>Total vendido</small>
            <strong>{$(total)}</strong>
          </div>
          <div className="vt-kpi">
            <small>Ganancia</small>
            <strong className="rp-verde">{$(a?.ganancia ?? 0)}</strong>
          </div>
          <div className="vt-kpi">
            <small>Margen</small>
            <strong>{pct(a?.ganancia ?? 0, total).toFixed(1)}%</strong>
          </div>
          <div className="vt-kpi">
            <small>Tickets</small>
            <strong>{tks}</strong>
          </div>
          <div className="vt-kpi">
            <small>Ticket promedio</small>
            <strong>{$(tks ? Math.round(total / tks) : 0)}</strong>
          </div>
          <div className="vt-kpi">
            <small>Piezas</small>
            <strong>{a?.piezas ?? 0}</strong>
          </div>
        </div>

        {!tks ? (
          <div className="rp-vacio">No hay ventas en este periodo.</div>
        ) : (
          <div className="rp-grid">
            {/* ---- Ventas por día ---- */}
            <section className="rp-card ancha">
              <header>
                <h3>Ventas por día</h3>
                {mejor && (
                  <span className="rp-nota">
                    Mejor día: <b>{aMx(mejor.dia)}</b> con {$(mejor.total)}
                  </span>
                )}
              </header>
              <div className="rp-dias">
                {dias.map((d) => (
                  <div key={d.dia} className="rp-col" title={`${aMx(d.dia)}\n${$(d.total)} · ${d.tickets} tickets`}>
                    <i className={d === mejor ? "top" : ""} style={{ height: `${Math.max(3, pct(d.total, maxDia))}%` }} />
                    <span>{dias.length <= 16 ? diaCorto(d.dia) : Number(d.dia.slice(8, 10))}</span>
                  </div>
                ))}
              </div>
            </section>

            {/* ---- Horas pico ---- */}
            <section className="rp-card">
              <header>
                <h3>Horas pico</h3>
                {pico && (
                  <span className="rp-nota">
                    Más gente: <b>{dos(pico.hora)}:00 – {dos(pico.hora)}:59</b>
                  </span>
                )}
              </header>
              <div className="rp-horas">
                {horas.map((h) => (
                  <div key={h.hora} className="rp-col" title={`${dos(h.hora)}:00 · ${h.tickets} tickets · ${$(h.total)}`}>
                    <i
                      className={h === pico ? "top" : ""}
                      style={{ height: `${h.tickets ? Math.max(4, pct(h.tickets, maxHora)) : 0}%` }}
                    />
                    <span>{h.hora % 3 === 0 ? h.hora : ""}</span>
                  </div>
                ))}
              </div>
            </section>

            {/* ---- Por categoría ---- */}
            <section className="rp-card">
              <header>
                <h3>Por categoría</h3>
              </header>
              <div className="rp-barras">
                {cats.map((c) => (
                  <div key={c.nombre} className="rp-hbar">
                    <span className="n">{c.nombre}</span>
                    <div className="b">
                      <i style={{ width: `${Math.max(2, pct(c.total, maxCat))}%` }} />
                    </div>
                    <b>{$(c.total)}</b>
                    <em>{pct(c.total, total).toFixed(0)}%</em>
                  </div>
                ))}
              </div>
            </section>

            {/* ---- Por cajero ---- */}
            <section className="rp-card">
              <header>
                <h3>Por cajero</h3>
              </header>
              <div className="rp-cajeros">
                {cajs.map((c, i) => (
                  <div key={c.nombre} className="rp-caj">
                    <span className={"rp-pos p" + i}>{i + 1}</span>
                    <div>
                      <b>{c.nombre}</b>
                      <small>
                        {c.tickets} tickets · prom. {$(c.tickets ? Math.round(c.total / c.tickets) : 0)}
                      </small>
                    </div>
                    <strong>{$(c.total)}</strong>
                  </div>
                ))}
              </div>
            </section>

            {/* ---- Efectivo vs tarjeta ---- */}
            <section className="rp-card">
              <header>
                <h3>¿Cómo te pagan?</h3>
              </header>
              <div className="rp-pago">
                <div className="rp-split">
                  <i className="efe" style={{ width: `${pEfe}%` }} />
                  <i className="tar" style={{ width: `${100 - pEfe}%` }} />
                </div>
                <div className="rp-leyenda">
                  <div>
                    <span className="pt efe" /> Efectivo
                    <b>{$(a?.efectivo ?? 0)}</b>
                    <em>{pEfe.toFixed(0)}%</em>
                  </div>
                  <div>
                    <span className="pt tar" /> Tarjeta
                    <b>{$(a?.tarjeta ?? 0)}</b>
                    <em>{(100 - pEfe).toFixed(0)}%</em>
                  </div>
                </div>
              </div>
            </section>

            {/* ---- Productos dormidos ---- */}
            <section className="rp-card media">
              <header>
                <h3>Productos dormidos</h3>
                <span className="rp-nota">
                  {dorm.length ? (
                    <>
                      No se vendieron en este periodo · <b className="rp-ambar">{$(detenido)}</b> detenidos en anaquel
                    </>
                  ) : (
                    "Todo lo que tienes en stock se movió. ¡Bien!"
                  )}
                </span>
              </header>
              {dorm.length > 0 && (
                <div className="rp-dorm">
                  {dorm.map((d) => (
                    <div key={d.nombre} className="rp-zz">
                      <span className="zz">zZ</span>
                      <div>
                        <b>{d.nombre}</b>
                        <small>
                          {d.categoria} · {d.stock} en stock
                        </small>
                      </div>
                      <strong>{$(d.valor)}</strong>
                    </div>
                  ))}
                </div>
              )}
            </section>
          </div>
        )}
      </div>
    </>
  );
}

// ============================== Corte de caja ==============================
// Billetes y monedas de México, en centavos.
const DENOM: [number, string][] = [
  [100000, "b"], [50000, "b"], [20000, "b"], [10000, "b"], [5000, "b"], [2000, "b"],
  [1000, "m"], [500, "m"], [200, "m"], [100, "m"], [50, "m"],
];
const etq = (c: number) => (c >= 100 ? `$${c / 100}` : `${c}¢`);

function Corte() {
  const [cajeros, setCajeros] = useState<Usr[]>([]);
  const [uid, setUid] = useState(0);
  const [fecha, setFecha] = useState(iso(new Date()));
  const [fondo, setFondo] = useState("500");
  const [mov, setMov] = useState<RMov | null>(null);
  const [cuenta, setCuenta] = useState<Record<number, number>>({});
  const [notas, setNotas] = useState("");
  const [hist, setHist] = useState<RCorte[]>([]);
  const [confirmar, setConfirmar] = useState(false);
  const [ok, setOk] = useState("");
  const [err, setErr] = useState("");

  useEffect(() => {
    ses
      .Usuarios()
      .then((r) => {
        const l = (r ?? []).filter((u) => u.activo);
        setCajeros(l);
        setUid((x) => x || (l.find((u) => u.rol === "cajero") ?? l[0])?.id || 0);
      })
      .catch((e) => setErr(msg(e)));
    cargarHist();
  }, []);

  useEffect(() => {
    if (!uid || !fecha) return;
    setErr("");
    api
      .Movimientos(uid, fecha)
      .then(setMov)
      .catch((e) => setErr(msg(e)));
  }, [uid, fecha]);

  function cargarHist() {
    api
      .Cortes()
      .then((r) => setHist(r ?? []))
      .catch((e) => setErr(msg(e)));
  }

  const poner = (d: number, n: number) => setCuenta({ ...cuenta, [d]: Math.max(0, Math.floor(n) || 0) });

  const abrio = mov?.abrio ?? ""; // si abrió caja, el fondo sale de su apertura
  const fondoC = abrio ? mov?.fondo ?? 0 : aCent(fondo);
  const esperado = fondoC + (mov?.efectivo ?? 0) + (mov?.entradas ?? 0) - (mov?.salidas ?? 0);
  const movs = mov?.movs ?? [];
  const contado = DENOM.reduce((s, [d]) => s + d * (cuenta[d] ?? 0), 0);
  const dif = contado - esperado;
  const yaHay = hist.some((h) => h.fecha === fecha && h.cajero === cajeros.find((c) => c.id === uid)?.nombre);

  async function guardar() {
    setConfirmar(false);
    try {
      const c = await api.GuardarCorte({ usuarioId: uid, fecha, fondo: fondoC, contado, notas } as RCorteForm);
      setOk(`Corte de ${c.cajero} guardado.`);
      setCuenta({});
      setNotas("");
      cargarHist();
    } catch (e) {
      setErr(msg(e));
    }
  }

  return (
    <div className="rp-panel">
      {err && <p className="pv-error">{err}</p>}
      {ok && (
        <div className="vt-guardado">
          <span>✓ {ok}</span>
          <button className="x" onClick={() => setOk("")}>
            ✕
          </button>
        </div>
      )}

      <div className="rc">
        {/* ---- Izquierda: quién, cuándo y cuánto debe haber ---- */}
        <section className="rp-card rc-datos">
          <header>
            <h3>Datos del corte</h3>
          </header>
          <label>
            Cajero
            <select value={uid} onChange={(e) => setUid(Number(e.target.value))}>
              {cajeros.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.nombre} {c.rol === "admin" ? "(admin)" : ""}
                </option>
              ))}
            </select>
          </label>
          <div className="rc-dos">
            <label>
              Día
              <input type="date" value={fecha} max={iso(new Date())} onChange={(e) => e.target.value && setFecha(e.target.value)} />
            </label>
            {abrio ? (
              <label>
                Fondo inicial
                <span className="rc-abrio">
                  {$(fondoC)} <small>abrió a las {abrio}</small>
                </span>
              </label>
            ) : (
              <label>
                Fondo inicial <small className="rc-sin">(no abrió caja)</small>
                <input inputMode="decimal" value={fondo} onChange={(e) => setFondo(e.target.value.replace(/[^\d.]/g, ""))} />
              </label>
            )}
          </div>

          <div className="rc-mov">
            <div>
              <small>Tickets</small>
              <b>{mov?.tickets ?? 0}</b>
            </div>
            <div>
              <small>En efectivo</small>
              <b>{$(mov?.efectivo ?? 0)}</b>
            </div>
            <div>
              <small>Con tarjeta</small>
              <b>{$(mov?.tarjeta ?? 0)}</b>
            </div>
            <div>
              <small>Entradas</small>
              <b className={mov?.entradas ? "rp-verde" : ""}>+{$(mov?.entradas ?? 0)}</b>
            </div>
            <div>
              <small>Salidas</small>
              <b className={mov?.salidas ? "rp-ambar" : ""}>−{$(mov?.salidas ?? 0)}</b>
            </div>
            <div>
              <small>Cancelados</small>
              <b className={mov?.cancelados ? "rp-rojo" : ""}>{mov?.cancelados ?? 0}</b>
            </div>
          </div>

          {movs.length > 0 && (
            <div className="rc-movs">
              {movs.map((m) => (
                <div key={m.id}>
                  <span>{m.hora}</span>
                  <span className="mo">{m.motivo}</span>
                  <b className={m.tipo === "entrada" ? "rp-verde" : "rp-ambar"}>
                    {m.tipo === "entrada" ? "+" : "−"}
                    {$(m.monto)}
                  </b>
                </div>
              ))}
            </div>
          )}

          <div className="rc-esperado">
            <small>
              Debe haber en caja <em>(fondo + efectivo + entradas − salidas)</em>
            </small>
            <strong>{$(esperado)}</strong>
          </div>

          <div className={"rc-res " + (!contado ? "nada" : dif === 0 ? "cuadra" : dif < 0 ? "falta" : "sobra")}>
            {!contado ? (
              <span>Cuenta el dinero de la caja →</span>
            ) : dif === 0 ? (
              <span>✓ ¡La caja cuadra!</span>
            ) : (
              <span>
                {dif < 0 ? "Faltan" : "Sobran"} <b>{$(Math.abs(dif))}</b>
              </span>
            )}
          </div>

          <textarea placeholder="Notas (opcional): ej. se pagó al repartidor del gas" value={notas} onChange={(e) => setNotas(e.target.value)} />
          <button className="pv-btn rc-guardar" disabled={!uid || yaHay} onClick={() => setConfirmar(true)}>
            {yaHay ? "Ya tiene corte este día" : "Guardar corte"}
          </button>
        </section>

        {/* ---- Derecha: contador de billetes y monedas ---- */}
        <section className="rp-card rc-cont">
          <header>
            <h3>Cuenta el efectivo</h3>
            <button className="rp-link" onClick={() => setCuenta({})} disabled={!contado}>
              Limpiar
            </button>
          </header>
          <div className="rc-filas">
            {DENOM.map(([d, t]) => (
              <div key={d} className="rc-fila">
                <span className={"rc-den " + t + " d" + d}>{etq(d)}</span>
                <button onClick={() => poner(d, (cuenta[d] ?? 0) - 1)}>−</button>
                <input inputMode="numeric" value={cuenta[d] || ""} placeholder="0" onChange={(e) => poner(d, Number(e.target.value))} />
                <button onClick={() => poner(d, (cuenta[d] ?? 0) + 1)}>+</button>
                <b>{cuenta[d] ? $(d * cuenta[d]) : "—"}</b>
              </div>
            ))}
          </div>
          <div className="rc-total">
            <small>Total contado</small>
            <strong>{$(contado)}</strong>
          </div>
        </section>
      </div>

      {/* ---- Historial ---- */}
      <section className="rp-card">
        <header>
          <h3>Cortes anteriores</h3>
        </header>
        {hist.length === 0 ? (
          <p className="rp-nota">Todavía no hay cortes guardados.</p>
        ) : (
          <div className="rc-hist">
            <div className="rc-h enc">
              <span>Día</span>
              <span>Cajero</span>
              <span className="num">Tickets</span>
              <span className="num">Debía haber</span>
              <span className="num">Contado</span>
              <span className="num">Diferencia</span>
              <span>Notas</span>
            </div>
            {hist.map((h) => (
              <div key={h.id} className="rc-h">
                <span>{aMx(h.fecha)}</span>
                <span>{h.cajero}</span>
                <span className="num">{h.tickets}</span>
                <span className="num">{$(h.fondo + h.efectivo + h.entradas - h.salidas)}</span>
                <span className="num">{$(h.contado)}</span>
                <span className="num">
                  <i className={"rc-pill " + (h.diferencia === 0 ? "cuadra" : h.diferencia < 0 ? "falta" : "sobra")}>
                    {h.diferencia === 0 ? "Cuadra" : (h.diferencia < 0 ? "−" : "+") + $(Math.abs(h.diferencia))}
                  </i>
                </span>
                <span className="tenue">{h.notas}</span>
              </div>
            ))}
          </div>
        )}
      </section>

      {confirmar && (
        <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && setConfirmar(false)}>
          <div className="vt-confirmar">
            <h3>¿Guardar el corte?</h3>
            <p>
              {cajeros.find((c) => c.id === uid)?.nombre} · {aMx(fecha)}
              <br />
              Debía haber <b>{$(esperado)}</b>, contaste <b>{$(contado)}</b>
              {dif !== 0 && (
                <>
                  {" "}
                  → {dif < 0 ? "faltan" : "sobran"} <b>{$(Math.abs(dif))}</b>
                </>
              )}
              .<br />
              Después ya no se puede cambiar.
            </p>
            <div className="vt-botones">
              <button className="pv-cancelar" onClick={() => setConfirmar(false)}>
                No, regresar
              </button>
              <button className="pv-btn" onClick={guardar}>
                Sí, guardar corte
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}