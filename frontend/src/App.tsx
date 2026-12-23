import { useEffect, useState, type ReactNode } from "react";
import { Caja as caja, Inventario as inv, Sesion as ses } from "../bindings/contrex";
import type { Usr } from "../bindings/contrex/models";
import CajaPant from "./Caja";
import Inventario from "./Inventario";
import Usuarios from "./Usuarios";
import Login from "./Login";
import General from "./General";
import Ventas from "./Ventas";
import Proveedores from "./Proveedores";
import Reportes from "./Reportes";
import MiCorte from "./MiCorte";
import Ajustes from "./Ajustes";
import "./App.css";

const ico: Record<string, ReactNode> = {
  dash: <path d="M3 11l9-7 9 7v9a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z" />,
  caja: (
    <>
      <circle cx="9" cy="20" r="1.5" />
      <circle cx="18" cy="20" r="1.5" />
      <path d="M2 3h3l2.6 12.2h11.2l2.2-8.2H6.3" />
    </>
  ),
  ventas: (
    <>
      <path d="M6 2h12v20l-3-2-3 2-3-2-3 2z" />
      <path d="M9 7h6M9 11h6M9 15h4" />
    </>
  ),
  inv: (
    <>
      <path d="M3 7l9-4 9 4v10l-9 4-9-4z" />
      <path d="M3 7l9 4 9-4M12 11v10" />
    </>
  ),
  prov: (
    <>
      <path d="M1 5h13v11H1zM14 9h4.5l3.5 3.5V16h-8z" />
      <circle cx="5.5" cy="18" r="2" />
      <circle cx="17.5" cy="18" r="2" />
    </>
  ),
  rep: <path d="M3 3v18h18M7 15l4-4 3 3 6-7" />,
  usr: (
    <>
      <circle cx="9" cy="8" r="3.5" />
      <path d="M2 20c0-3.5 3-6 7-6s7 2.5 7 6M16 4.5a3.5 3.5 0 0 1 0 7M18 14c2.5.6 4 2.8 4 6" />
    </>
  ),
  ajustes: (
    <>
      <circle cx="12" cy="12" r="3" />
      <path d="M12 2v3M12 19v3M2 12h3M19 12h3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M4.9 19.1L7 17M17 7l2.1-2.1" />
    </>
  ),
  salir: <path d="M14 4h5a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1h-5M10 17l-5-5 5-5M5 12h11" />,
  campana: <path d="M6 16V11a6 6 0 0 1 12 0v5l2 2H4zM10 21h4" />,
};

const Ico = ({ n }: { n: string }) => (
  <svg className="icono" viewBox="0 0 24 24">
    {ico[n]}
  </svg>
);

const Marca = () => (
  <div className="marca">
    <svg viewBox="0 0 120 90" width="34">
      <defs>
        <linearGradient id="gm" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#34d399" />
          <stop offset="1" stopColor="#065f46" />
        </linearGradient>
      </defs>
      <path d="M18 10h62l28 35-28 35H18a8 8 0 0 1-8-8V18a8 8 0 0 1 8-8z" fill="url(#gm)" />
      <circle cx="88" cy="45" r="6" fill="#fff" />
      <path d="M26 28v34M33 28v34M38 28v34M45 28v34M52 28v34M57 28v34M64 28v34" stroke="#fff" strokeWidth="3.5" />
    </svg>
    <span>
      <b>CON</b>TREX
    </span>
  </div>
);

const iniciales = (n: string) =>
  n
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0].toUpperCase())
    .join("");

// ---------- Secciones del administrador ----------
const SECC = [
  { id: "dash", t: "General" },
  { id: "caja", t: "Caja" },
  { id: "ventas", t: "Ventas" },
  { id: "inv", t: "Inventario" },
  { id: "prov", t: "Proveedores" },
  { id: "rep", t: "Reportes" },
  { id: "usr", t: "Usuarios" },
] as const;

type Secc = (typeof SECC)[number]["id"] | "ajustes";

export default function App() {
  const [usr, setUsr] = useState<Usr | null>(null);
  const [listo, setListo] = useState(false);

  // Si recargas la ventana en modo dev, la sesión sigue viva en Go.
  useEffect(() => {
    ses.Actual().then((u) => {
      setUsr(u ?? null);
      setListo(true);
    });
  }, []);

  async function salir() {
    await caja.Cancelar(); // que el siguiente usuario no herede el carrito
    await ses.Salir();
    setUsr(null);
  }

  if (!listo) return null;
  if (!usr) return <Login onEntrar={setUsr} />;

  // Cada rol tiene su propia "casa".
  return usr.rol === "admin" ? <Admin usr={usr} salir={salir} /> : <Cajero usr={usr} salir={salir} />;
}

// ---------- Barra de arriba ----------
function Barra({ titulo, usr, salir, alertas }: { titulo: ReactNode; usr: Usr; salir: () => void; alertas?: number }) {
  const [preg, setPreg] = useState(false);
  return (
    <header className="barra">
      <h1>{titulo}</h1>

        <button className="btn-salir" onClick={() => setPreg(true)}>
        <Ico n="salir" />
        Salir
      </button>
      {alertas !== undefined && (
        <span className="campana" title={alertas ? `${alertas} productos con stock bajo` : "Sin alertas"}>
          <Ico n="campana" />
          {alertas > 0 && <i />}
        </span>
      )}
      <span className="avatar" title={`${usr.nombre} (${usr.rol === "admin" ? "Administrador" : "Cajero"})`}>
        {usr.foto ? <img src={usr.foto} alt="" /> : iniciales(usr.nombre)}
      </span>

      {preg && (
        <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && setPreg(false)}>
          <div className="vt-confirmar">
            <h3>¿Cerrar sesión?</h3>
            <p>
              Vas a salir como <b>{usr.nombre}</b>.
              <br />
              Si hay una venta sin cobrar en la caja, se va a cancelar.
            </p>
            <div className="vt-botones">
              <button className="pv-cancelar" autoFocus onClick={() => setPreg(false)}>
                No, quedarme
              </button>
              <button className="pv-btn" onClick={salir}>
                Sí, cerrar sesión
              </button>
            </div>
          </div>
        </div>
      )}

    </header>
  );
}

// ---------- Cajero: la caja y su corte ----------
function Cajero({ usr, salir }: { usr: Usr; salir: () => void }) {
  const [v, setV] = useState<"caja" | "corte">("caja");

  return (
    <div className="app">
      <Barra titulo={<Marca />} usr={usr} salir={salir} />
      <main className="contenido cj-main">
        <div className="cj-tabs">
          <button className={v === "caja" ? "on" : ""} onClick={() => setV("caja")}>
            Caja
          </button>
          <button className={v === "corte" ? "on" : ""} onClick={() => setV("corte")}>
            Mi corte
          </button>
        </div>
        <div className="cj-vista">
          {v === "caja" ? (
            <CajaPant />
          ) : (
            <div className="cj-pad">
              <MiCorte irCaja={() => setV("caja")} />
            </div>
          )}
        </div>
      </main>
    </div>
  );
}

// ---------- Admin: menú lateral ----------
function Admin({ usr, salir }: { usr: Usr; salir: () => void }) {
  const [s, setS] = useState<Secc>("dash"); // el admin empieza en General
  const [bajos, setBajos] = useState(0); // productos con stock bajo

  // Cada vez que cambias de sección, actualiza el contador de stock bajo.
  useEffect(() => {
    inv.Bajos().then((r) => setBajos(r?.length ?? 0));
  }, [s]);

  const titulo = s === "ajustes" ? "Ajustes" : SECC.find((x) => x.id === s)!.t;

  const item = (id: Secc, t: string, globo = 0) => (
    <button key={id} className={s === id ? "activo" : ""} onClick={() => setS(id)}>
      <Ico n={id} />
      {t}
      {globo > 0 && <span className="globo">{globo}</span>}
    </button>
  );

  return (
    <div className="app admin">
      <aside className="lateral">
        <Marca />
        <hr />
        <nav>{SECC.map((x) => item(x.id, x.t, x.id === "inv" ? bajos : 0))}</nav>
        <nav className="abajo">{item("ajustes", "Ajustes")}</nav>
      </aside>

      <div className="derecha">
        <Barra titulo={titulo} usr={usr} salir={salir} alertas={bajos} />
        <main className="contenido">
          {s === "dash" && <General />}
          {s === "caja" && <CajaPant />}
          {s === "ventas" && <Ventas />}
          {s === "inv" && <Inventario />}
          {s === "prov" && <Proveedores />}
          {s === "rep" && <Reportes />}
          {s === "usr" && <Usuarios />}
          {s === "ajustes" && <Ajustes />}
        </main>
      </div>
    </div>
  );
}