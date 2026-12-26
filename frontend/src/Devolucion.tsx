import { useEffect, useRef, useState } from "react";
import { Caja as api, Sesion as ses } from "../bindings/contrex";
import type { RDev, RDevForm, RVentaDev } from "../bindings/contrex/models";
import { $, msg } from "./util";
import "./Turno.css"; // ventanas (.tn-*)
import "./Devolucion.css";

const MOTIVOS = ["Producto dañado", "Caducado", "Se equivocó de producto", "No lo quiso"];

// Ventana para devolver productos de un ticket
export default function Devolucion({ cerrar, hecho }: { cerrar: () => void; hecho: () => void }) {
  const [folio, setFolio] = useState("");
  const [v, setV] = useState<RVentaDev | null>(null);
  const [cant, setCant] = useState<Record<number, number>>({});
  const [motivo, setMotivo] = useState("");
  const [esAdmin, setEsAdmin] = useState(true);
  const [admU, setAdmU] = useState("");
  const [admC, setAdmC] = useState("");
  const [listo, setListo] = useState<RDev | null>(null);
  const [err, setErr] = useState("");
  const campo = useRef<HTMLInputElement>(null);

  useEffect(() => {
    ses
      .Actual()
      .then((u) => setEsAdmin(u?.rol === "admin"))
      .catch(() => setEsAdmin(false));
  }, []);

  // Escape cierra la ventana
  useEffect(() => {
    const k = (e: KeyboardEvent) => e.key === "Escape" && cerrar();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [cerrar]);

  async function buscar() {
    const id = Number(folio.replace(/\D/g, ""));
    if (!id) return;
    setErr("");
    setV(null);
    setCant({});
    try {
      setV(await api.BuscarVenta(id));
    } catch (e) {
      setErr(msg(e));
    }
  }

  const lineas = v?.lineas ?? [];
  const total = lineas.reduce((s, l) => s + l.precio * (cant[l.productoId] ?? 0), 0);
  const poner = (id: number, n: number, max: number) => setCant({ ...cant, [id]: Math.min(max, Math.max(0, n)) });
  const todo = () => setCant(Object.fromEntries(lineas.map((l) => [l.productoId, l.vendida - l.devuelta])));
  const nada = lineas.every((l) => l.vendida - l.devuelta <= 0);

  async function devolver() {
    if (!v) return;
    setErr("");
    const f: RDevForm = {
      ventaId: v.id,
      items: lineas.map((l) => ({ productoId: l.productoId, cant: cant[l.productoId] ?? 0 })).filter((i) => i.cant > 0),
      motivo,
      admUsuario: esAdmin ? "" : admU,
      admClave: esAdmin ? "" : admC,
    };
    try {
      setListo(await api.Devolver(f));
      hecho();
    } catch (e) {
      setErr(msg(e));
    }
  }

  // ---- Listo ----
  if (listo)
    return (
      <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && cerrar()}>
        <div className="tn-ventana">
          <div className="tn-icono">
            <svg viewBox="0 0 24 24">
              <path d="M20 6L9 17l-5-5" />
            </svg>
          </div>
          <h2>Devolución hecha</h2>
          <p>
            {listo.metodo === "efectivo" ? (
              <>
                Entrega al cliente <b>{$(listo.total)}</b> en efectivo de la caja.
              </>
            ) : (
              <>
                Regresa <b>{$(listo.total)}</b> a la tarjeta del cliente desde la terminal.
              </>
            )}
            <br />
            Los productos ya regresaron al inventario.
          </p>
          <button type="button" className="pv-btn tn-abrir" autoFocus onClick={cerrar}>
            Listo
          </button>
        </div>
      </div>
    );

  return (
    <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && cerrar()}>
      <div className="tn-ventana dv">
        <button type="button" className="tn-x" onClick={cerrar} title="Cerrar">
          ✕
        </button>
        <h2>Devolución</h2>
        <p>Busca el ticket y elige qué productos regresa el cliente.</p>

        <div className="dv-buscar">
          <span>#</span>
          <input
            ref={campo}
            autoFocus
            inputMode="numeric"
            placeholder="Folio del ticket"
            value={folio}
            onChange={(e) => setFolio(e.target.value.replace(/\D/g, ""))}
            onKeyDown={(e) => e.key === "Enter" && buscar()}
          />
          <button type="button" onClick={buscar} disabled={!folio}>
            Buscar
          </button>
        </div>

        {err && <p className="pv-error">{err}</p>}

        {v && (
          <>
            <div className="dv-tk">
              <b>Ticket #{v.id}</b>
              <span>
                {v.fecha} · {v.cajero}
              </span>
              <i className={"dv-met " + v.metodo}>{v.metodo === "tarjeta" ? "Tarjeta" : "Efectivo"}</i>
            </div>

            {v.cancelada ? (
              <p className="tn-hay">Esta venta está cancelada: no se puede devolver.</p>
            ) : nada ? (
              <p className="tn-hay">Ya se devolvió todo lo de este ticket.</p>
            ) : (
              <>
                <div className="dv-lista">
                  <div className="dv-enc">
                    <span>Producto</span>
                    <button type="button" className="dv-todo" onClick={todo}>
                      Devolver todo
                    </button>
                  </div>
                  {lineas.map((l) => {
                    const max = l.vendida - l.devuelta;
                    const n = cant[l.productoId] ?? 0;
                    return (
                      <div key={l.productoId} className={"dv-lin" + (max <= 0 ? " fuera" : n > 0 ? " sel" : "")}>
                        <div className="dv-nom">
                          <b>{l.nombre}</b>
                          <small>
                            {$(l.precio)} c/u · vendió {l.vendida}
                            {l.devuelta > 0 && ` · ya devolvió ${l.devuelta}`}
                          </small>
                        </div>
                        {max > 0 ? (
                          <div className="dv-cant">
                            <button type="button" onClick={() => poner(l.productoId, n - 1, max)} disabled={n <= 0}>
                              −
                            </button>
                            <span>
                              {n}
                              <small>/{max}</small>
                            </span>
                            <button type="button" onClick={() => poner(l.productoId, n + 1, max)} disabled={n >= max}>
                              +
                            </button>
                          </div>
                        ) : (
                          <span className="dv-ya">Devuelto</span>
                        )}
                      </div>
                    );
                  })}
                </div>

                <label>
                  Motivo
                  <input
                    className="tn-motivo"
                    value={motivo}
                    maxLength={80}
                    placeholder="¿Por qué lo regresa?"
                    onChange={(e) => setMotivo(e.target.value)}
                  />
                </label>
                <div className="tn-chips">
                  {MOTIVOS.map((m) => (
                    <button type="button" key={m} className={motivo === m ? "on" : ""} onClick={() => setMotivo(m)}>
                      {m}
                    </button>
                  ))}
                </div>

                {!esAdmin && (
                  <div className="dv-aut">
                    <b>🔒 Autorización del administrador</b>
                    <div>
                      <input placeholder="Usuario" value={admU} onChange={(e) => setAdmU(e.target.value)} />
                      <input type="password" placeholder="Contraseña" value={admC} onChange={(e) => setAdmC(e.target.value)} />
                    </div>
                  </div>
                )}

                <button
                  type="button"
                  className="pv-btn tn-abrir sal"
                  disabled={!total || !motivo.trim() || (!esAdmin && (!admU || !admC))}
                  onClick={devolver}
                >
                  Devolver {$(total)} {v.metodo === "tarjeta" ? "a la tarjeta" : "en efectivo"}
                </button>
              </>
            )}
          </>
        )}
      </div>
    </div>
  );
}
