import { $ } from "./util";
import "./Reportes.css"; // estilos del contador (.rc-*)

export const DENOM: [number, string][] = [
  [100000, "b"], [50000, "b"], [20000, "b"], [10000, "b"], [5000, "b"], [2000, "b"],
  [1000, "m"], [500, "m"], [200, "m"], [100, "m"], [50, "m"],
];
const etq = (c: number) => (c >= 100 ? `$${c / 100}` : `${c}¢`);

export type Cuenta = Record<number, number>; 

export const sumar = (c: Cuenta) => DENOM.reduce((s, [d]) => s + d * (c[d] ?? 0), 0);

export default function Contador({ cuenta, setCuenta, titulo = "Cuenta el efectivo" }: { cuenta: Cuenta; setCuenta: (c: Cuenta) => void; titulo?: string }) {
  const poner = (d: number, n: number) => setCuenta({ ...cuenta, [d]: Math.max(0, Math.floor(n) || 0) });
  const total = sumar(cuenta);

  return (
    <section className="rp-card rc-cont">
      <header>
        <h3>{titulo}</h3>
        <button className="rp-link" onClick={() => setCuenta({})} disabled={!total}>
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
        <strong>{$(total)}</strong>
      </div>
    </section>
  );
}
