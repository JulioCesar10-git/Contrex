import { useEffect, useState } from "react";
import { Ventas as api } from "../bindings/contrex";
import type { VDetalle, VMes, VPeriodo, VTicket } from "../bindings/contrex/models";
import { $, msg } from "./util";
import "./Inventario.css"; // buscador, botones y ventanas (.pv-*)
import "./Ventas.css";

// ---- Fechas ----
const dos = (n: number) => String(n).padStart(2, "0");
const iso = (d: Date) => `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}`;
const aMx = (s: string) => s.slice(0, 10).split("-").reverse().join("/"); 
const hora = (s: string) => s.slice(11, 16); 
const MES = ["Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"];
const corta = (s: string) => `${MES[Number(s.slice(5, 7)) - 1]} ${Number(s.slice(8, 10))}, ${s.slice(0, 4)}`;

export default function Ventas() {
  const [rango, setRango] = useState<{ desde: string; hasta: string } | null>(null); // null = lista

  return rango ? (
    <Detalle inicial={rango} regresar={() => setRango(null)} />
  ) : (
    <Lista abrir={(desde, hasta) => setRango({ desde, hasta })} />
  );
}

// ======================= Lista de reportes por mes =======================
function Lista({ abrir }: { abrir: (desde: string, hasta: string) => void }) {
  const [meses, setMeses] = useState<VMes[]>([]);
  const [txt, setTxt] = useState("");
  const [verFiltros, setVerFiltros] = useState(false);
  const [anio, setAnio] = useState("");
  const [err, setErr] = useState("");

  useEffect(() => {
    api
      .Meses()
      .then((r) => setMeses(r ?? []))
      .catch((e) => setErr(msg(e)));
  }, []);

  const anios = [...new Set(meses.map((m) => m.desde.slice(0, 4)))];
  const t = txt.trim().toUpperCase();
  const lista = meses.filter((m) => (!t || m.nombre.includes(t)) && (!anio || m.desde.startsWith(anio)));

  // "Hoy" y "Este mes" para abrir rápido sin buscar en la lista
  const hoy = new Date();
  const inicioMes = iso(new Date(hoy.getFullYear(), hoy.getMonth(), 1));

  return (
    <div className="pv">
      <div className="pv-top">
        <label className="pv-buscar">
          <svg viewBox="0 0 24 24">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-4-4" />
          </svg>
          <input value={txt} onChange={(e) => setTxt(e.target.value)} placeholder="Buscar reporte (ej. diciembre)" />
        </label>
        <button className="pv-btn" onClick={() => abrir(iso(hoy), iso(hoy))}>
          Ventas de hoy
        </button>
        <button className={"pv-btn" + (verFiltros || anio ? " on" : "")} onClick={() => setVerFiltros(!verFiltros)}>
          <svg viewBox="0 0 24 24">
            <path d="M3 5h18l-7 8v6l-4-2v-4z" />
          </svg>
          Filtros
        </button>
      </div>

      {verFiltros && (
        <div className="pv-filtros">
          <select value={anio} onChange={(e) => setAnio(e.target.value)}>
            <option value="">Todos los años</option>
            {anios.map((a) => (
              <option key={a}>{a}</option>
            ))}
          </select>
          <button className="pv-chip" onClick={() => abrir(inicioMes, iso(hoy))}>
            Este mes hasta hoy
          </button>
        </div>
      )}

      <div className="vt-titulo">
        <h2>Reportes de ventas por mes</h2>
        <span>
          Total: <b>{lista.length} reportes</b>
        </span>
      </div>

      {err && <div className="pv-error">{err}</div>}

      <div className="vt-tabla">
        <div className="vt-fila vt-enc">
          <span>No.</span>
          <span>Nombre</span>
          <span>Última venta</span>
          <span className="num">Tickets</span>
          <span className="num">Piezas</span>
          <span className="num">Total</span>
          <span className="num">Ganancia</span>
          <span />
        </div>
        {lista.map((m, i) => (
          <div key={m.nombre} className="vt-fila" onDoubleClick={() => abrir(m.desde, m.hasta)}>
            <span className="vt-no">{dos(i + 1)}</span>
            <strong>{m.nombre}</strong>
            <span className="tenue">{corta(m.ultima)}</span>
            <span className="num">{m.tickets}</span>
            <span className="num">{m.piezas}</span>
            <strong className="num">{$(m.total)}</strong>
            <span className="num verde">{$(m.ganancia)}</span>
            <span className="vt-acc">
              <button className="vt-ico" title="Ver detalle" onClick={() => abrir(m.desde, m.hasta)}>
                <Ojo />
              </button>
            </span>
          </div>
        ))}
        {lista.length === 0 && <p className="pv-vacio">Todavía no hay ventas registradas.</p>}
      </div>
    </div>
  );
}

// ======================= Detalle de un periodo =======================
function Detalle({ inicial, regresar }: { inicial: { desde: string; hasta: string }; regresar: () => void }) {
  const [desde, setDesde] = useState(inicial.desde);
  const [hasta, setHasta] = useState(inicial.hasta);
  const [p, setP] = useState<VPeriodo | null>(null);
  const [txt, setTxt] = useState("");
  const [menu, setMenu] = useState(false); // menú de exportar
  const [archivo, setArchivo] = useState(""); // último archivo exportado
  const [ticket, setTicket] = useState<VDetalle | null>(null);
  const [cancelar, setCancelar] = useState<VTicket | null>(null);
  const [err, setErr] = useState("");
  const [impreso, setImpreso] = useState(""); // aviso de "ticket enviado a la impresora"

  const cargar = () =>
    api
      .Periodo(desde, hasta)
      .then((r) => {
        setP(r);
        setErr("");
      })
      .catch((e) => setErr(msg(e)));

  useEffect(() => {
    cargar();
  }, [desde, hasta]);

  async function exportar(formato: string) {
    setMenu(false);
    try {
      setArchivo(await api.Exportar(desde, hasta, formato));
    } catch (e) {
      setErr(msg(e));
    }
  }

  async function verTicket(id: number) {
    try {
      setTicket(await api.Ticket(id));
    } catch (e) {
      setErr(msg(e));
    }
  }

  async function reimprimir(id: number) {
    setErr("");
    try {
      await api.Reimprimir(id);
      setImpreso(`Ticket #${id} enviado a la impresora`);
      setTimeout(() => setImpreso(""), 3000);
    } catch (e) {
      setErr(msg(e));
    }
  }

  async function confirmarCancelar() {
    if (!cancelar) return;
    try {
      await api.Cancelar(cancelar.id);
      setCancelar(null);
      setTicket(null);
      cargar();
    } catch (e) {
      setErr(msg(e));
      setCancelar(null);
    }
  }

  const t = txt.trim().toLowerCase();
  const tickets = (p?.tickets ?? []).filter((x) => !t || `#${x.id} ${x.cajero} ${x.metodo}`.toLowerCase().includes(t));
  const productos = p?.productos ?? [];
  const promedio = p && p.nTickets > 0 ? Math.round(p.total / p.nTickets) : 0;

  return (
    <div className="pv vt-det">
      {/* ---------- Encabezado ---------- */}
      <div className="vt-cabeza">
        <button className="pv-atras vt-atras" onClick={regresar} title="Regresar">
          <svg viewBox="0 0 24 24">
            <path d="M10 6l-6 6 6 6M4 12h11a5 5 0 0 1 5 5v1" />
          </svg>
        </button>
        <h2>
          Detalles del reporte: <b>{p?.nombre ?? "…"}</b>
        </h2>
        <div className="vt-exportar">
          <button className="pv-btn" onClick={() => setMenu(!menu)} disabled={!p}>
            Exportar
            <svg viewBox="0 0 24 24">
              <path d="M12 4v11M7 10l5 5 5-5M5 20h14" />
            </svg>
          </button>
          {menu && (
            <div className="vt-menu">
              <b>Exportar reporte</b>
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

      {impreso && (
        <div className="vt-guardado">
          <span>🖨 {impreso}</span>
        </div>
      )}

      {archivo && (
        <div className="vt-guardado">
          <span>
            ✓ Reporte guardado en <code>{archivo}</code>
          </span>
          <button onClick={() => api.Abrir(archivo).catch((e) => setErr(msg(e)))}>Abrir</button>
          <button className="x" onClick={() => setArchivo("")}>
            ✕
          </button>
        </div>
      )}
      {err && <div className="pv-error">{err}</div>}

      <div className="vt-panel">
        {/* Rango de fechas (se puede cambiar) */}
        <div className="vt-rango">
          <b>Rango de fechas del reporte</b>
          <input type="date" value={desde} max={hasta} onChange={(e) => e.target.value && setDesde(e.target.value)} />
          <span>—</span>
          <input type="date" value={hasta} min={desde} onChange={(e) => e.target.value && setHasta(e.target.value)} />
        </div>

        {/* Resumen */}
        {p && (
          <div className="vt-kpis">
            <Kpi t="Total vendido" v={$(p.total)} fuerte />
            <Kpi t="Ganancia" v={$(p.ganancia)} verde />
            <Kpi t="Tickets" v={String(p.nTickets)} sub={`Promedio ${$(promedio)}`} />
            <Kpi t="Piezas" v={String(p.piezas)} />
            <Kpi t="Efectivo" v={$(p.efectivo)} />
            <Kpi t="Tarjeta" v={$(p.tarjeta)} />
            <Kpi t="Cancelados" v={String(p.cancelados)} rojo={p.cancelados > 0} />
          </div>
        )}

        <div className="vt-cols">
          {/* ---------- Tickets ---------- */}
          <section>
            <h3>
              <span>Tickets ({tickets.length})</span>
            </h3>
            <input className="vt-buscar" value={txt} onChange={(e) => setTxt(e.target.value)} placeholder="Buscar folio o cajero…" />
            <div className="vt-lista">
              {tickets.map((x) => (
                <div key={x.id} className={"vt-tk" + (x.cancelada ? " cancelada" : "")}>
                  <div className="vt-tk-info" onClick={() => verTicket(x.id)}>
                    <strong>#{x.id}</strong>
                    <small>
                      {aMx(x.fecha)} · {hora(x.fecha)} · {x.cajero}
                    </small>
                  </div>
                  {x.cancelada ? (
                    <span className="vt-chip rojo">Cancelada</span>
                  ) : (
                    <span className={"vt-chip " + x.metodo}>{x.metodo === "tarjeta" ? "Tarjeta" : "Efectivo"}</span>
                  )}
                  <span className="vt-pz">{x.piezas} pz</span>
                  <strong className="vt-tot">{$(x.total)}</strong>
                  <button className="vt-ico" title="Ver ticket" onClick={() => verTicket(x.id)}>
                    <Ojo />
                  </button>
                  <button className="vt-ico" title="Reimprimir ticket" onClick={() => reimprimir(x.id)}>
                    <Impr />
                  </button>
                  <button className="vt-ico rojo" title="Cancelar venta" disabled={x.cancelada} onClick={() => setCancelar(x)}>
                    <Bote />
                  </button>
                </div>
              ))}
              {tickets.length === 0 && <p className="vt-nada">No hay tickets en este periodo.</p>}
            </div>
          </section>

          {/* ---------- Productos vendidos ---------- */}
          <section>
            <h3>
              <span>Productos vendidos ({productos.length})</span>
            </h3>
            <div className="vt-lista">
              {productos.map((x) => (
                <div key={x.id} className="vt-prod">
                  <span className="vt-nom">{x.nombre}</span>
                  <span className="pv-cat">{x.categoria || "Otros"}</span>
                  <span className="vt-pz">{x.piezas} pz</span>
                  <strong className="vt-tot">{$(x.total)}</strong>
                </div>
              ))}
              {productos.length === 0 && <p className="vt-nada">No se vendieron productos en este periodo.</p>}
            </div>
          </section>
        </div>

        <button className="vt-regresar" onClick={regresar}>
          Regresar
        </button>
      </div>

      {ticket && (
        <VerTicket
          d={ticket}
          cerrar={() => setTicket(null)}
          cancelar={() => setCancelar(ticket.ticket)}
          imprimir={() => reimprimir(ticket.ticket.id)}
        />
      )}
      {cancelar && <Confirmar t={cancelar} no={() => setCancelar(null)} si={confirmarCancelar} />}
    </div>
  );
}

function Kpi({ t, v, sub, verde, rojo, fuerte }: { t: string; v: string; sub?: string; verde?: boolean; rojo?: boolean; fuerte?: boolean }) {
  return (
    <div className={"vt-kpi" + (verde ? " verde" : "") + (rojo ? " rojo" : "") + (fuerte ? " fuerte" : "")}>
      <small>{t}</small>
      <strong>{v}</strong>
      {sub && <em>{sub}</em>}
    </div>
  );
}

// ---------- Ventana: ticket ----------
function VerTicket({ d, cerrar, cancelar, imprimir }: { d: VDetalle; cerrar: () => void; cancelar: () => void; imprimir: () => void }) {
  const t = d.ticket;
  const lineas = d.lineas ?? [];
  return (
    <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && cerrar()}>
      <div className="vt-ticket">
        {t.cancelada && <div className="vt-sello">CANCELADA</div>}
        <h3>CONTREX</h3>
        <p className="c">Ticket #{t.id}</p>
        <p className="c">
          {aMx(t.fecha)} {hora(t.fecha)} · Atendió: {t.cajero}
        </p>
        <hr />
        {lineas.map((l, i) => (
          <div key={i} className="vt-lin">
            <span>
              {l.cant} x {l.nombre}
              <small>{$(l.precio)} c/u</small>
            </span>
            <b>{$(l.subtotal)}</b>
          </div>
        ))}
        <hr />
        <div className="vt-lin vt-total">
          <span>TOTAL</span>
          <b>{$(t.total)}</b>
        </div>
        <div className="vt-lin">
          <span>Pagó ({t.metodo})</span>
          <b>{$(d.pagado)}</b>
        </div>
        <div className="vt-lin">
          <span>Cambio</span>
          <b>{$(d.cambio)}</b>
        </div>
        <button className="pv-btn vt-reimp" onClick={imprimir}>
          🖨 Reimprimir ticket
        </button>
        <div className="vt-botones">
          <button className="pv-cancelar" onClick={cerrar}>
            Cerrar
          </button>
          {!t.cancelada && (
            <button className="vt-btn-rojo" onClick={cancelar}>
              Cancelar venta
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

// ---------- Ventana: confirmar cancelación ----------
function Confirmar({ t, no, si }: { t: VTicket; no: () => void; si: () => void }) {
  return (
    <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && no()}>
      <div className="vt-confirmar">
        <div className="vt-alerta">
          <svg viewBox="0 0 24 24">
            <path d="M12 3l10 18H2zM12 10v5M12 18v.5" />
          </svg>
        </div>
        <h3>¿Seguro que quieres cancelar la venta #{t.id}?</h3>
        <p>
          Se quitará de los totales y{" "}
          {t.piezas === 1 ? "la pieza regresará" : <>las <b>{t.piezas} piezas</b> regresarán</>} al inventario. El
          ticket quedará en el historial marcado como cancelado.
        </p>
        <div className="vt-botones">
          <button className="pv-cancelar" onClick={no}>
            No, regresar
          </button>
          <button className="vt-btn-rojo" onClick={si}>
            Sí, cancelar venta
          </button>
        </div>
      </div>
    </div>
  );
}

const Ojo = () => (
  <svg viewBox="0 0 24 24">
    <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
    <circle cx="12" cy="12" r="3" />
  </svg>
);
const Impr = () => (
  <svg viewBox="0 0 24 24">
    <path d="M6 9V3h12v6M6 18H4v-7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v7h-2M6 14h12v7H6z" />
  </svg>
);
const Bote = () => (
  <svg viewBox="0 0 24 24">
    <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />
  </svg>
);
