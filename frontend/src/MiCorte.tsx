import { useEffect, useState } from "react";
import { Caja as api } from "../bindings/contrex";
import type { RCorte, RMiCorte } from "../bindings/contrex/models";
import Contador, { sumar, type Cuenta } from "./Contador";
import { $, msg } from "./util";
import "./Inventario.css"; // botones y ventanas (.pv-*)
import "./Ventas.css"; // confirmación (.vt-*)
import "./Reportes.css"; // tarjetas (.rp-*, .rc-*)
import "./MiCorte.css";

// Corte de caja del cajero
export default function MiCorte({ irCaja }: { irCaja: () => void }) {
  const [mc, setMc] = useState<RMiCorte | null>(null);
  const [cuenta, setCuenta] = useState<Cuenta>({});
  const [notas, setNotas] = useState("");
  const [confirmar, setConfirmar] = useState(false);
  const [err, setErr] = useState("");

  const cargar = () =>
    api
      .MiCorte()
      .then(setMc)
      .catch((e) => setErr(msg(e)));
  useEffect(() => {
    cargar();
  }, []);

  const contado = sumar(cuenta);

  async function cerrar() {
    setConfirmar(false);
    setErr("");
    try {
      await api.CerrarCaja(contado, notas);
      await cargar();
    } catch (e) {
      setErr(msg(e));
    }
  }

  if (!mc) return err ? <p className="pv-error">{err}</p> : null;

  // ---- No ha abierto caja ----
  if (!mc.abierta)
    return (
      <div className="mc-vacio">
        <div className="mc-ico">
          <svg viewBox="0 0 24 24">
            <rect x="3" y="10" width="18" height="10" rx="2" />
            <path d="M7 10V7a5 5 0 0 1 10 0v3" />
          </svg>
        </div>
        <h2>Todavía no abres caja hoy</h2>
        <p>Para hacer tu corte, primero abre la caja y haz tus ventas del día.</p>
        <button className="pv-btn" onClick={irCaja}>
          Ir a la caja
        </button>
      </div>
    );

  // ---- Ya hizo el corte: resultado ----
  if (mc.hecho) return <Resultado c={mc.corte} />;

  // ---- Contar el efectivo ----
  return (
    <div className="mc">
      <section className="rp-card mc-datos">
        <header>
          <h3>Cierre de caja</h3>
        </header>
        <div className="mc-info">
          <div>
            <small>Abriste caja</small>
            <b>{mc.hora}</b>
          </div>
          <div>
            <small>Ventas de hoy</small>
            <b>{mc.tickets} tickets</b>
          </div>
        </div>

        <ol className="mc-pasos">
          <li>
            Saca <b>todo</b> el efectivo de la caja, también el fondo con el que abriste.
          </li>
          <li>Cuenta los billetes y monedas y anótalos en el contador.</li>
          <li>Revisa el total y presiona "Cerrar caja".</li>
        </ol>

        <div className="mc-contado">
          <small>Contaste</small>
          <strong>{$(contado)}</strong>
        </div>

        <textarea className="mc-notas" placeholder="Notas (opcional): ej. un billete de $50 roto" value={notas} onChange={(e) => setNotas(e.target.value)} />
        {err && <p className="pv-error">{err}</p>}
        <button className="pv-btn mc-cerrar" onClick={() => setConfirmar(true)}>
          Cerrar caja
        </button>
        <p className="mc-aviso">Después del corte ya no podrás cobrar hoy.</p>
      </section>

      <Contador cuenta={cuenta} setCuenta={setCuenta} titulo="Cuenta el efectivo de tu caja" />

      {confirmar && (
        <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && setConfirmar(false)}>
          <div className="vt-confirmar">
            <h3>¿Cerrar tu caja?</h3>
            <p>
              Contaste <b>{$(contado)}</b> en efectivo.
              <br />
              Después de cerrar ya no podrás cobrar ni sacar o meter dinero hoy.
            </p>
            <div className="vt-botones">
              <button type="button" className="pv-cancelar" autoFocus onClick={() => setConfirmar(false)}>
                No, volver a contar
              </button>
              <button type="button" className="pv-btn" onClick={cerrar}>
                Sí, cerrar caja
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// Resultado del corte: cuadró, faltó o sobro
function Resultado({ c }: { c: RCorte }) {
  const esperado = c.fondo + c.efectivo + c.entradas - c.salidas;
  const d = c.diferencia;
  const est = d === 0 ? "cuadra" : d < 0 ? "falta" : "sobra";

  return (
    <div className="mc-res">
      <section className={"rp-card mc-final " + est}>
        <div className="mc-sello">{d === 0 ? "✓" : d < 0 ? "−" : "+"}</div>
        <h2>{d === 0 ? "¡Tu caja cuadró!" : d < 0 ? `Faltaron ${$(-d)}` : `Sobraron ${$(d)}`}</h2>
        <p>{d === 0 ? "Buen trabajo, todo está en orden." : "Ya quedó registrado. El encargado lo va a revisar."}</p>

        <div className="mc-tabla">
          <div>
            <span>Fondo inicial</span>
            <b>{$(c.fondo)}</b>
          </div>
          <div>
            <span>Ventas en efectivo</span>
            <b>+{$(c.efectivo)}</b>
          </div>
          {c.entradas > 0 && (
            <div>
              <span>Entradas</span>
              <b>+{$(c.entradas)}</b>
            </div>
          )}
          {c.salidas > 0 && (
            <div>
              <span>Salidas</span>
              <b>−{$(c.salidas)}</b>
            </div>
          )}
          <div className="tot">
            <span>Debía haber</span>
            <b>{$(esperado)}</b>
          </div>
          <div className="tot">
            <span>Contaste</span>
            <b>{$(c.contado)}</b>
          </div>
          <div className={"dif " + est}>
            <span>Diferencia</span>
            <b>{d === 0 ? "$0.00" : (d < 0 ? "−" : "+") + $(Math.abs(d))}</b>
          </div>
        </div>

        <div className="mc-extra">
          {c.tickets} tickets · {$(c.tarjeta)} con tarjeta
          {c.notas && <em>“{c.notas}”</em>}
        </div>
        <p className="mc-aviso">Tu caja quedó cerrada por hoy.</p>
      </section>
    </div>
  );
}
