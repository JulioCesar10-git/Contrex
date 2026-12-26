import { useEffect, useRef, useState } from "react";
import { Caja as api } from "../bindings/contrex";
import type { RTurno } from "../bindings/contrex/models";
import Devolucion from "./Devolucion";
import { $, aCent, msg } from "./util";
import "./Inventario.css"; // fondo de las ventanas (.pv-fondo) y botones
import "./Turno.css";

// Barra de arriba de la Caja: apertura de caja y entradas/salidas de efectivo.
// act cambia después de cada cobro, para refrescar "En caja".
export default function Turno({ act, onListo }: { act: number; onListo?: () => void }) {
  const [t, setT] = useState<RTurno | null>(null); // null = cargando
  const [mov, setMov] = useState<"entrada" | "salida" | null>(null);
  const [dev, setDev] = useState(false); // ventana de devolución
  const [ver, setVer] = useState(0); // sube para volver a cargar el turno
  const [err, setErr] = useState("");

  useEffect(() => {
    api
      .Turno()
      .then(setT)
      .catch((e) => setErr(msg(e)));
  }, [act, ver]);

  if (!t) return err ? <p className="pv-error">{err}</p> : null;
  if (!t.abierta)
    return (
      <Apertura
        abrir={async (f) => {
          setT(await api.AbrirCaja(f));
          onListo?.();
        }}
      />
    );

  if (t.cerrada)
    return (
      <div className="tn-capa">
        <div className="tn-ventana">
          <div className="tn-icono gris">
            <svg viewBox="0 0 24 24">
              <rect x="3" y="10" width="18" height="10" rx="2" />
              <path d="M7 10V7a5 5 0 0 1 10 0v3" />
            </svg>
          </div>
          <h2>Caja cerrada</h2>
          <p>Ya se hizo el corte de caja de hoy. Mañana podrás abrirla de nuevo.</p>
        </div>
      </div>
    );

  const movs = t.movs ?? [];
  return (
    <>
      <div className="tn-barra">
        <span className="tn-punto" />
        <span>
          Caja abierta desde las <b>{t.hora}</b>
        </span>
        <span className="tn-sep" />
        <span title={`Fondo ${$(t.fondo)} + ventas ${$(t.ventas)} + entradas ${$(t.entradas)} − salidas ${$(t.salidas)}`}>
          En caja: <b>{$(t.enCaja)}</b>
        </span>
        <div className="tn-btns">
          <button type="button" className="tn-btn dev" onClick={() => setDev(true)}>
            ↩ Devolución
          </button>
          <button type="button" className="tn-btn ent" onClick={() => setMov("entrada")}>
            + Entrada
          </button>
          <button type="button" className="tn-btn sal" onClick={() => setMov("salida")}>
            − Salida
          </button>
        </div>
      </div>

      {dev && (
        <Devolucion
          cerrar={() => {
            setDev(false);
            onListo?.();
          }}
          hecho={() => setVer(ver + 1)}
        />
      )}

      {mov && (
        <Movimiento
          tipo={mov}
          setTipo={setMov}
          t={t}
          cerrar={() => {
            setMov(null);
            onListo?.();
          }}
          guardar={async (monto, motivo) => setT(await api.MovEfectivo(mov, monto, motivo))}
          hay={movs.length}
        />
      )}
    </>
  );
}

// ============================ Abrir caja ============================
const RAPIDOS = [0, 20000, 50000, 100000];

function Apertura({ abrir }: { abrir: (fondo: number) => Promise<void> }) {
  const [fondo, setFondo] = useState("500");
  const [err, setErr] = useState("");
  const [abriendo, setAbriendo] = useState(false);
  const campo = useRef<HTMLInputElement>(null);

  async function ok() {
    if (abriendo) return;
    setErr("");
    setAbriendo(true);
    try {
      await abrir(aCent(fondo));
    } catch (x) {
      setErr(msg(x));
      setAbriendo(false);
    }
  }

  const h = new Date().getHours();
  const saludo = h < 12 ? "¡Buenos días!" : h < 19 ? "¡Buenas tardes!" : "¡Buenas noches!";

  return (
    <div className="tn-capa">
      <div className="tn-ventana" onKeyDown={(e) => e.key === "Enter" && ok()}>
        <div className="tn-icono">
          <svg viewBox="0 0 24 24">
            <rect x="3" y="10" width="18" height="10" rx="2" />
            <path d="M7 10V7a5 5 0 0 1 9.6-2" />
          </svg>
        </div>
        <h2>Abrir caja</h2>
        <p>
          {saludo} Antes de empezar a cobrar, cuenta el efectivo que hay en la caja para el cambio.
        </p>

        <label>
          Fondo inicial
          <div className="tn-monto">
            <span>$</span>
            <input
              ref={campo}
              autoFocus
              inputMode="decimal"
              value={fondo}
              onChange={(e) => setFondo(e.target.value.replace(/[^\d.]/g, ""))}
              onFocus={(e) => e.target.select()}
            />
          </div>
        </label>
        <div className="tn-rapidos">
          {RAPIDOS.map((c) => (
            <button
              type="button"
              key={c}
              className={aCent(fondo) === c ? "on" : ""}
              onClick={() => {
                setFondo(String(c / 100));
                campo.current?.focus();
              }}
            >
              {c ? $(c).replace(".00", "") : "Sin fondo"}
            </button>
          ))}
        </div>

        {err && <p className="pv-error">{err}</p>}
        <button type="button" className="pv-btn tn-abrir" disabled={abriendo} onClick={ok}>
          {abriendo ? "Abriendo..." : "Abrir caja y empezar"}
        </button>
      </div>
    </div>
  );
}

// ======================= Entrada / salida de efectivo =======================
const MOTIVOS = {
  entrada: ["Cambio del banco", "Fondo extra", "Pago de un fiado"],
  salida: ["Pago a proveedor", "Pago del gas", "Compra de insumos", "Retiro del dueño"],
};

function Movimiento({
  tipo,
  setTipo,
  t,
  cerrar,
  guardar,
  hay,
}: {
  tipo: "entrada" | "salida";
  setTipo: (x: "entrada" | "salida") => void;
  t: RTurno;
  cerrar: () => void;
  guardar: (monto: number, motivo: string) => Promise<void>;
  hay: number;
}) {
  const [monto, setMonto] = useState("");
  const [motivo, setMotivo] = useState("");
  const [err, setErr] = useState("");
  const [listo, setListo] = useState("");
  const movs = t.movs ?? [];

  // Escape cierra la ventana, esté donde este el foco
  useEffect(() => {
    const k = (e: KeyboardEvent) => e.key === "Escape" && cerrar();
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [cerrar]);

  // Al cambiar de entrada a salida, se limpia el mensaje
  useEffect(() => {
    setErr("");
    setListo("");
  }, [tipo]);

  async function ok() {
    if (!monto || !motivo.trim()) return;
    setErr("");
    try {
      await guardar(aCent(monto), motivo);
      setListo(`${tipo === "entrada" ? "Entrada" : "Salida"} de ${$(aCent(monto))} registrada`);
      setMonto("");
      setMotivo("");
    } catch (x) {
      setErr(msg(x));
    }
  }

  return (
    <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && cerrar()}>
      <div className="tn-ventana ancha" onKeyDown={(e) => e.key === "Enter" && ok()}>
        <button type="button" className="tn-x" onClick={cerrar} title="Cerrar">
          ✕
        </button>
        <h2>Movimiento de efectivo</h2>
        <p>Dinero que entra o sale de la caja y que no es una venta.</p>

        <div className="tn-tipo">
          <button type="button" className={"ent" + (tipo === "entrada" ? " on" : "")} onClick={() => setTipo("entrada")}>
            + Entrada
            <small>Meter dinero</small>
          </button>
          <button type="button" className={"sal" + (tipo === "salida" ? " on" : "")} onClick={() => setTipo("salida")}>
            − Salida
            <small>Sacar dinero</small>
          </button>
        </div>

        <div className="tn-campos">
          <label>
            Monto
            <div className="tn-monto chico">
              <span>$</span>
              <input autoFocus inputMode="decimal" value={monto} placeholder="0.00" onChange={(e) => setMonto(e.target.value.replace(/[^\d.]/g, ""))} />
            </div>
          </label>
          <label>
            Motivo
            <input
              className="tn-motivo"
              value={motivo}
              maxLength={80}
              placeholder={tipo === "entrada" ? "¿De dónde viene el dinero?" : "¿Para qué se sacó el dinero?"}
              onChange={(e) => setMotivo(e.target.value)}
            />
          </label>
        </div>
        <div className="tn-chips">
          {MOTIVOS[tipo].map((m) => (
            <button type="button" key={m} className={motivo === m ? "on" : ""} onClick={() => setMotivo(m)}>
              {m}
            </button>
          ))}
        </div>

        {tipo === "salida" && (
          <p className="tn-hay">
            Hay <b>{$(t.enCaja)}</b> en la caja.
          </p>
        )}
        {err && <p className="pv-error">{err}</p>}
        {listo && <p className="tn-listo">✓ {listo}</p>}

        <button
          type="button"
          className={"pv-btn tn-abrir" + (tipo === "salida" ? " sal" : "")}
          disabled={!monto || !motivo.trim()}
          onClick={ok}
        >
          Registrar {tipo}
        </button>

        {hay > 0 && (
          <div className="tn-lista">
            <b>Movimientos de hoy</b>
            {movs.map((m) => (
              <div key={m.id} className="tn-mov">
                <span className="h">{m.hora}</span>
                <span className="m">{m.motivo}</span>
                <b className={m.tipo === "entrada" ? "ent" : "sal"}>
                  {m.tipo === "entrada" ? "+" : "−"}
                  {$(m.monto)}
                </b>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
