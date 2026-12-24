import { useEffect, useRef, useState } from "react";
import { Caja as api, Inventario as inv } from "../bindings/contrex";
import type { Estado, Prod, Ticket } from "../bindings/contrex/models";
import { $, msg } from "./util";
import Turno from "./Turno";
import "./Caja.css";

type Metodo = "efectivo" | "tarjeta";

const vacio: Estado = { items: [], total: 0, piezas: 0 };

const esNombre = (t: string) => /\D/.test(t.trim());

export default function Caja() {
  const [est, setEst] = useState<Estado>(vacio);
  const [cod, setCod] = useState("");
  const [pago, setPago] = useState("");
  const [metodo, setMetodo] = useState<Metodo>("efectivo");
  const [tk, setTk] = useState<Ticket | null>(null);
  const [err, setErr] = useState("");
  const [sug, setSug] = useState<Prod[]>([]); 
  const [sel, setSel] = useState(0); 
  const scan = useRef<HTMLInputElement>(null);

  const items = est.items ?? [];

  useEffect(() => {
    api.Ver().then(setEst);
  }, []);

  useEffect(() => {
    if (!err) return;
    const t = setTimeout(() => setErr(""), 3000);
    return () => clearTimeout(t);
  }, [err]);

  useEffect(() => {
    const t = cod.trim();
    if (!esNombre(t) || t.length < 2) {
      setSug([]);
      return;
    }
    const id = setTimeout(async () => {
      try {
        const r = (await inv.Buscar(t)) ?? [];
        setSug(r.slice(0, 8));
        setSel(0);
      } catch (e) {
        setErr(msg(e));
      }
    }, 150);
    return () => clearTimeout(id);
  }, [cod]);

  const foco = () => scan.current?.focus();

  async function run(p: Promise<Estado>) {
    try {
      setEst(await p);
      setErr("");
    } catch (e) {
      setErr(msg(e));
      setEst(await api.Ver()); 
    }
    foco();
  }

  function escanear(e: React.FormEvent) {
    e.preventDefault();
    const c = cod.trim();
    if (!c) return;
    if (sug.length > 0) return elegir(sug[sel]); 
    if (esNombre(c)) return setErr(`No hay productos que coincidan con "${c}"`);
    setCod("");
    setTk(null);
    run(api.Escanear(c));
  }

  function elegir(p: Prod) {
    setCod("");
    setSug([]);
    setTk(null);
    run(api.Agregar(p.id));
  }

  function teclas(e: React.KeyboardEvent) {
    if (sug.length === 0) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setSel((sel + 1) % sug.length);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setSel((sel - 1 + sug.length) % sug.length);
    } else if (e.key === "Escape") {
      setCod("");
    }
  }

  function cambiar(id: number, v: string, actual: number) {
    const n = parseInt(v, 10);
    if (!n || n === actual) return;
    run(api.Cambiar(id, n));
  }

  const pagoC = Math.round((parseFloat(pago) || 0) * 100);
  const cambio = pagoC - est.total;
  const falta = pago !== "" && cambio < 0;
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
        <Turno act={tk?.id ?? 0} onListo={() => scan.current?.focus()} />
        <form onSubmit={escanear} className="buscador">
          <input
            ref={scan}
            className="scan"
            autoFocus
            value={cod}
            onChange={(e) => setCod(e.target.value)}
            onKeyDown={teclas}
            placeholder="Escanea el código o escribe el nombre del producto"
          />
          {sug.length > 0 && (
            <ul className="sug">
              {sug.map((p, i) => (
                <li
                  key={p.id}
                  className={(i === sel ? "marcado " : "") + (p.stock <= 0 ? "agotado" : "")}
                  onMouseEnter={() => setSel(i)}
                  onMouseDown={(e) => {
                    e.preventDefault();
                    elegir(p);
                  }}
                >
                  <span>
                    {p.nombre}
                    <small>{p.codigo}</small>
                  </span>
                  <span className="der-sug">
                    {$(p.precio)}
                    <small>{p.stock > 0 ? `${p.stock} en stock` : "Agotado"}</small>
                  </span>
                </li>
              ))}
            </ul>
          )}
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
                      key={it.cant} 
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
            <div className={"cambio" + (falta ? " falta" : "")}>
              <span>{falta ? "Falta" : "Cambio"}</span>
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
            <button
              type="button"
              className="tk-impr"
              onClick={() =>
                api
                  .Reimprimir(tk.id)
                  .then(() => setErr(""))
                  .catch((e) => setErr(msg(e)))
                  .finally(foco)
              }
            >
              🖨 Imprimir ticket
            </button>
          </div>
        )}
      </aside>
    </div>
  );
}