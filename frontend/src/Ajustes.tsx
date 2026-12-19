import { useEffect, useState } from "react";
import { Ajustes as api } from "../bindings/contrex";
import type { AConf, AResp } from "../bindings/contrex/models";
import { msg } from "./util";
import "./Inventario.css"; // botones (.pv-*)
import "./Reportes.css"; // pestañas y tarjetas (.rp-*)
import "./Ajustes.css";

type Tab = "neg" | "imp" | "resp";

const VACIO: AConf = { nombre: "", direccion: "", telefono: "", rfc: "", mensaje: "", impresora: "", ancho: 32, auto: false };

export default function Ajustes() {
  const [tab, setTab] = useState<Tab>("neg");
  const [conf, setConf] = useState<AConf>(VACIO);
  const [orig, setOrig] = useState<AConf>(VACIO);
  const [vista, setVista] = useState("");
  const [ok, setOk] = useState("");
  const [err, setErr] = useState("");

  useEffect(() => {
    api
      .Ver()
      .then((c) => {
        setConf(c);
        setOrig(c);
      })
      .catch((e) => setErr(msg(e)));
  }, []);

  // Vista previa
  useEffect(() => {
    const t = setTimeout(() => {
      api
        .Vista(conf)
        .then(setVista)
        .catch(() => {});
    }, 150);
    return () => clearTimeout(t);
  }, [conf]);

  // Mensaje que se quita solo
  useEffect(() => {
    if (!ok) return;
    const t = setTimeout(() => setOk(""), 3000);
    return () => clearTimeout(t);
  }, [ok]);

  const cambio = JSON.stringify(conf) !== JSON.stringify(orig);
  const poner = (k: keyof AConf, v: string | number | boolean) => {
    setErr("");
    setConf({ ...conf, [k]: v });
  };

  async function guardar() {
    setErr("");
    try {
      const c = await api.Guardar(conf);
      setConf(c);
      setOrig(c);
      setOk("Cambios guardados");
    } catch (e) {
      setErr(msg(e));
    }
  }

  return (
    <div className="pv rp aj">
      <div className="rp-top">
        <div className="rp-tabs">
          <button className={tab === "neg" ? "on" : ""} onClick={() => setTab("neg")}>
            <svg viewBox="0 0 24 24">
              <path d="M3 9l1.5-5h15L21 9M3 9v11h18V9M3 9h18M9 20v-6h6v6" />
            </svg>
            Negocio
          </button>
          <button className={tab === "imp" ? "on" : ""} onClick={() => setTab("imp")}>
            <svg viewBox="0 0 24 24">
              <path d="M6 9V3h12v6M6 18H4v-7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v7h-2M6 14h12v7H6z" />
            </svg>
            Impresora
          </button>
          <button className={tab === "resp" ? "on" : ""} onClick={() => setTab("resp")}>
            <svg viewBox="0 0 24 24">
              <ellipse cx="12" cy="5" rx="8" ry="3" />
              <path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3" />
            </svg>
            Respaldos
          </button>
        </div>
        {ok && <span className="aj-ok">✓ {ok}</span>}
      </div>

      {tab === "resp" ? (
        <Respaldos />
      ) : (
        <div className="rp-panel aj-cols">
          <section className="rp-card aj-form">
            {tab === "neg" ? <Negocio conf={conf} poner={poner} /> : <Impresora conf={conf} poner={poner} setErr={setErr} setOk={setOk} />}

            {err && <p className="pv-error">{err}</p>}
            <div className="aj-pie">
              {cambio && <span>Tienes cambios sin guardar</span>}
              <button className="pv-cancelar" disabled={!cambio} onClick={() => setConf(orig)}>
                Deshacer
              </button>
              <button className="pv-btn" disabled={!cambio} onClick={guardar}>
                Guardar cambios
              </button>
            </div>
          </section>

          <section className="aj-prev">
            <header>
              <h3>Vista previa del ticket</h3>
              <span>Papel de {conf.ancho === 48 ? "80" : "58"} mm</span>
            </header>
            <div className="aj-papel-zona">
              <pre className={"aj-papel" + (conf.ancho === 48 ? " ancho" : "")}>{vista}</pre>
            </div>
          </section>
        </div>
      )}
    </div>
  );
}

// ================================ Negocio ================================
type Props = { conf: AConf; poner: (k: keyof AConf, v: string | number | boolean) => void };

function Negocio({ conf, poner }: Props) {
  return (
    <>
      <header>
        <h3>Datos del negocio</h3>
        <span className="rp-nota">Así aparecen en el ticket</span>
      </header>
      <label>
        Nombre del negocio *
        <input value={conf.nombre} maxLength={60} placeholder="ej. Abarrotes Contreras" onChange={(e) => poner("nombre", e.target.value)} />
      </label>
      <label>
        Dirección
        <textarea
          rows={2}
          value={conf.direccion}
          maxLength={120}
          placeholder="Calle, número, colonia, ciudad"
          onChange={(e) => poner("direccion", e.target.value)}
        />
      </label>
      <div className="aj-dos">
        <label>
          Teléfono
          <input value={conf.telefono} maxLength={20} placeholder="722 123 4567" onChange={(e) => poner("telefono", e.target.value)} />
        </label>
        <label>
          <span>
            RFC <small>(opcional)</small>
          </span>
          <input
            value={conf.rfc}
            maxLength={13}
            placeholder="COJA900101AB1"
            className="aj-mayus"
            onChange={(e) => poner("rfc", e.target.value.toUpperCase().replace(/\s/g, ""))}
          />
        </label>
      </div>
      <label>
        Mensaje al final del ticket
        <input value={conf.mensaje} maxLength={80} placeholder="¡Gracias por su compra!" onChange={(e) => poner("mensaje", e.target.value)} />
      </label>
    </>
  );
}

// =============================== Impresora ===============================
function Impresora({ conf, poner, setErr, setOk }: Props & { setErr: (s: string) => void; setOk: (s: string) => void }) {
  const [lista, setLista] = useState<string[] | null>(null); // null = buscando
  const [imprimiendo, setImprimiendo] = useState(false);

  function buscar() {
    setLista(null);
    api
      .Impresoras()
      .then((l) => setLista(l ?? []))
      .catch((e) => {
        setLista([]);
        setErr(msg(e));
      });
  }
  useEffect(buscar, []);

  async function prueba() {
    setErr("");
    setImprimiendo(true);
    try {
      await api.Prueba(conf);
      setOk("Ticket de prueba enviado a la impresora");
    } catch (e) {
      setErr(msg(e));
    }
    setImprimiendo(false);
  }

  // Si la impresora guardada ya no está conectada, igual se muestra
  const opciones = lista && conf.impresora && !lista.includes(conf.impresora) ? [conf.impresora, ...lista] : lista ?? [];

  return (
    <>
      <header>
        <h3>Impresora de tickets</h3>
        <button className="rp-link" onClick={buscar}>
          ↻ Buscar impresoras
        </button>
      </header>

      <label>
        Impresora
        <select value={conf.impresora} onChange={(e) => poner("impresora", e.target.value)} disabled={lista === null}>
          <option value="">{lista === null ? "Buscando..." : "— Sin impresora —"}</option>
          {opciones.map((p) => (
            <option key={p} value={p}>
              {p} {lista && !lista.includes(p) ? "(no conectada)" : ""}
            </option>
          ))}
        </select>
      </label>
      {lista !== null && lista.length === 0 && (
        <p className="aj-aviso">
          No se encontró ninguna impresora. Conéctala y agrégala en la configuración de impresoras de tu sistema; luego
          presiona <b>Buscar impresoras</b>.
        </p>
      )}

      <div className="aj-sub">Ancho del papel</div>
      <div className="aj-anchos">
        {[
          [32, "58 mm", "La más común en tienditas"],
          [48, "80 mm", "Ticket más ancho"],
        ].map(([n, t, d]) => (
          <button key={n} className={"aj-ancho" + (conf.ancho === n ? " on" : "")} onClick={() => poner("ancho", n)}>
            <i className={n === 48 ? "g" : ""} />
            <b>{t}</b>
            <small>{d}</small>
          </button>
        ))}
      </div>

      <label className="aj-switch">
        <input type="checkbox" checked={conf.auto} onChange={(e) => poner("auto", e.target.checked)} />
        <span className="sw" />
        <div>
          <b>Imprimir el ticket al cobrar</b>
          <small>Cada venta saldrá impresa sola, sin tener que presionar nada.</small>
        </div>
      </label>

      <button className="pv-cancelar aj-prueba" onClick={prueba} disabled={!conf.impresora || imprimiendo}>
        {imprimiendo ? "Imprimiendo..." : "🖨  Imprimir ticket de prueba"}
      </button>
    </>
  );
}

// =============================== Respaldos ===============================
const tam = (b: number) => (b >= 1048576 ? `${(b / 1048576).toFixed(1)} MB` : `${Math.max(1, Math.round(b / 1024))} KB`);

// Dias que han pasado
function diasDesde(f: string) {
  const [d, m, y] = f.slice(0, 10).split("/").map(Number);
  const t = new Date(y, m - 1, d).getTime();
  const hoy = new Date();
  hoy.setHours(0, 0, 0, 0);
  return Math.round((hoy.getTime() - t) / 86400000);
}

function Respaldos() {
  const [lista, setLista] = useState<AResp[]>([]);
  const [haciendo, setHaciendo] = useState(false);
  const [nuevo, setNuevo] = useState("");
  const [err, setErr] = useState("");

  const cargar = () =>
    api
      .Respaldos()
      .then((l) => setLista(l ?? []))
      .catch((e) => setErr(msg(e)));
  useEffect(() => {
    cargar();
  }, []);

  async function respaldar() {
    setErr("");
    setHaciendo(true);
    try {
      const r = await api.Respaldar();
      setNuevo(r.nombre);
      await cargar();
    } catch (e) {
      setErr(msg(e));
    }
    setHaciendo(false);
  }

  const ult = lista[0];
  const dias = ult ? diasDesde(ult.fecha) : -1;
  const estado = !ult ? "nunca" : dias > 7 ? "viejo" : "bien";

  return (
    <div className="rp-panel">
      <section className="rp-card aj-hero">
        <div className={"aj-escudo " + estado}>
          <svg viewBox="0 0 24 24">
            <path d="M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z" />
            {estado === "bien" ? <path d="M8.5 12l2.5 2.5 4.5-5" /> : <path d="M12 8v5M12 16.5v.5" />}
          </svg>
        </div>
        <div className="aj-hero-txt">
          <h3>Respaldo de la base de datos</h3>
          <p>
            Guarda una copia de <b>todo</b>: productos, ventas, usuarios, proveedores y cortes. Hazlo al cerrar el día y
            copia el archivo a una USB o a la nube, por si se descompone la computadora.
          </p>
          <span className={"aj-ult " + estado}>
            {estado === "nunca"
              ? "Todavía no tienes ningún respaldo"
              : `Último respaldo: ${dias === 0 ? "hoy" : dias === 1 ? "ayer" : `hace ${dias} días`} (${ult.fecha})`}
          </span>
        </div>
        <div className="aj-hero-btns">
          <button className="pv-btn" onClick={respaldar} disabled={haciendo}>
            {haciendo ? "Respaldando..." : "Hacer respaldo ahora"}
          </button>
          <button className="pv-cancelar" onClick={() => api.AbrirRespaldos().catch((e) => setErr(msg(e)))}>
            Abrir carpeta
          </button>
        </div>
      </section>

      {err && <p className="pv-error">{err}</p>}

      <section className="rp-card">
        <header>
          <h3>Respaldos guardados</h3>
          <span className="rp-nota">Documentos / Contrex / Respaldos</span>
        </header>
        {lista.length === 0 ? (
          <p className="rp-nota aj-izq">Aquí aparecerán tus respaldos.</p>
        ) : (
          <div className="aj-lista">
            {lista.map((r) => (
              <div key={r.nombre} className={"aj-resp" + (r.nombre === nuevo ? " nuevo" : "")}>
                <span className="ico">
                  <svg viewBox="0 0 24 24">
                    <ellipse cx="12" cy="6" rx="7" ry="2.5" />
                    <path d="M5 6v12c0 1.4 3.1 2.5 7 2.5s7-1.1 7-2.5V6" />
                  </svg>
                </span>
                <b>{r.nombre}</b>
                <span>{r.fecha}</span>
                <span className="num">{tam(r.tam)}</span>
                {r.nombre === nuevo && <i className="aj-nuevo">Nuevo</i>}
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
