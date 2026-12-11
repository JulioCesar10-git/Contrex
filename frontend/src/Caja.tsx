import { useEffect, useRef, useState } from "react";
import { Caja as api } from "../bindings/contrex";
import type { Estado, Ticket } from "../bindings/contrex/models";
import "./Caja.css";

type Metodo = "efectivo" | "tarjeta";

const vacio: Estado = { items: [], total: 0, piezas: 0 };

const $ = (c: number) =>
  (c / 100).toLocaleString("es-MX", { style: "currency", currency: "MXN" });

const msg = (e: unknown) =>
  e instanceof Error ? e.message : String((e as { message?: string })?.message ?? e);

export default function Caja() {
  const [est, setEst] = useState<Estado>(vacio);
  const [cod, setCod] = useState("");
  const [pago, setPago] = useState("");
  const [metodo, setMetodo] = useState<Metodo>("efectivo");
  const [tk, setTk] = useState<Ticket | null>(null);
  const [err, setErr] = useState("");
  const scan = useRef<HTMLInputElement>(null);

  // Go puede mandar la lista como null
  const items = est.items ?? [];

  // Carga el carrito
  useEffect(() => {
    api.Ver().then(setEst);
  }, []);

  useEffect(() => {
    if (!err) return;
    const t = setTimeout(() => setErr(""), 3000);
    return () => clearTimeout(t);
  }, [err]);

  // Regresa el cursor al campo del lector
  const foco = () => scan.current?.focus();

  // Ejecuta una llamada a Go que regresa el Estado y actualiza la pantalla
  async function run(p: Promise<Estado>) {
    try {
      setEst(await p);
      setErr("");
    } catch (e) {
      setErr(msg(e));
      setEst(await api.Ver()); // si falló, recargamos como quedó
    }
    foco();
  }

  function escanear(e: React.FormEvent) {
    e.preventDefault(); // evita que el formulario recargue la página
    const c = cod.trim();
    if (!c) return;
    setCod("");
    setTk(null);
    run(api.Escanear(c));
  }

  function cambiar(id: number, v: string, actual: number) {
    const n = parseInt(v, 10);
    if (!n || n === actual) return;
    run(api.Cambiar(id, n));
  }

  // Cálculos para el panel de cobro
  const pagoC = Math.round((parseFloat(pago) || 0) * 100);
  const cambio = pagoC - est.total;
  const puede =
    items.length > 0 && (metodo === "tarjeta" || pagoC >= est.total);

  async function cobrar() {
    if (!puede) return;
    try {
      const t = await api.Cobrar(metodo === "efectivo" ? pagoC : 0, metodo);
      setTk(t);
      setPago("");
      setEst(await api.Ver());
    } catch (e) {
      setErr(msg(e));
    }
    foco();
  }

  // Atajo de teclado: F12 cobra.
  useEffect(() => {
    const tecla = (e: KeyboardEvent) => {
      if (e.key === "F12") {
        e.preventDefault();
        cobrar();
      }
    };
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  });

  return (
    <div className="caja">
      {/* ------- Izquierda: lector y carrito ------- */}
      <section className="izq">
        <form onSubmit={escanear}>
          <input
            ref={scan}
            className="scan"
            autoFocus
            value={cod}
            onChange={(e) => setCod(e.target.value)}
            placeholder="Escanea o escribe el código y presiona Enter"
          />
        </form>

        {err && <div className="error">{err}</div>}

        <div className="tabla">
          <table>
            <thead>
              <tr>
                <th>Producto</th>
                <th className="num">Precio</th>
                <th className="num">Cant.</th>
                <th className="num">Subtotal</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {items.map((it) => (
                <tr key={it.id}>
                  <td>
                    {it.nombre}
                    <small>{it.codigo}</small>
                  </td>
                  <td className="num">{$(it.precio)}</td>
                  <td className="num">
                    <input
                      key={it.cant} // se reinicia cuando Go cambia la cantidad
                      className="cant"
                      type="number"
                      min={1}
                      defaultValue={it.cant}
                      onBlur={(e) => cambiar(it.id, e.target.value, it.cant)}
                      onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
                    />
                  </td>
                  <td className="num">{$(it.subtotal)}</td>
                  <td>
                    <button className="quitar" title="Quitar" onClick={() => run(api.Quitar(it.id))}>
                      ✕
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {items.length === 0 && <p className="vacio">Escanea un producto para empezar</p>}
        </div>
      </section>

      {/* ------- Derecha: total y cobro ------- */}
      <aside className="der">
        <div className="total">
          <span>Total</span>
          <strong>{$(est.total)}</strong>
          <small>{est.piezas} artículos</small>
        </div>

        <div className="metodos">
          {(["efectivo", "tarjeta"] as Metodo[]).map((m) => (
            <button key={m} className={m === metodo ? "activo" : ""} onClick={() => setMetodo(m)}>
              {m === "efectivo" ? "💵 Efectivo" : "💳 Tarjeta"}
            </button>
          ))}
        </div>

        {metodo === "efectivo" && (
          <div className="pago">
            <label>Paga con</label>
            <input
              type="number"
              min={0}
              step="0.01"
              value={pago}
              onChange={(e) => setPago(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && cobrar()}
              placeholder="0.00"
            />
            <div className="rapidos">
              <button onClick={() => setPago((est.total / 100).toFixed(2))}>Exacto</button>
              {[100, 200, 500].map((b) => (
                <button key={b} onClick={() => setPago(String(b))}>
                  ${b}
                </button>
              ))}
            </div>
            <div className={"cambio" + (cambio < 0 ? " falta" : "")}>
              <span>{cambio < 0 ? "Falta" : "Cambio"}</span>
              <strong>{pago ? $(Math.abs(cambio)) : "—"}</strong>
            </div>
          </div>
        )}

        <button className="cobrar" disabled={!puede} onClick={cobrar}>
          Cobrar <kbd>F12</kbd>
        </button>
        <button className="cancelar" disabled={items.length === 0} onClick={() => run(api.Cancelar())}>
          Cancelar venta
        </button>

        {tk && (
          <div className="ticket">
            <span>✓ Venta #{tk.id} registrada</span>
            <strong>Cambio: {$(tk.cambio)}</strong>
          </div>
        )}
      </aside>
    </div>
  );
}