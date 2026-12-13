import { useEffect, useState } from "react";
import { Caja as caja, Sesion as ses } from "../bindings/contrex";
import type { Usr } from "../bindings/contrex/models";
import CajaPant from "./Caja";
import Inventario from "./Inventario";
import Usuarios from "./Usuarios";
import Login from "./Login";
import Pronto from "./Pronto";
import "./App.css";

// Secciones del administrador, en el orden del menú lateral
const SECC = [
  { id: "dash", t: "Dashboard", ico: "📊" },
  { id: "caja", t: "Caja", ico: "🛒" },
  { id: "ventas", t: "Ventas", ico: "🧾" },
  { id: "inv", t: "Inventario", ico: "📦" },
  { id: "prov", t: "Proveedores", ico: "🚚" },
  { id: "rep", t: "Reportes", ico: "📈" },
  { id: "usr", t: "Usuarios", ico: "👥" },
] as const;

type Secc = (typeof SECC)[number]["id"];

export default function App() {
  const [usr, setUsr] = useState<Usr | null>(null);
  const [listo, setListo] = useState(false);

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

  return usr.rol === "admin" ? (
    <Admin usr={usr} salir={salir} />
  ) : (
    <Cajero usr={usr} salir={salir} />
  );
}

// ---------- Cajero: solo la caja, a pantalla completa ----------
function Cajero({ usr, salir }: { usr: Usr; salir: () => void }) {
  return (
    <div className="app">
      <header className="barra">
        <span className="logo">Contrex</span>
        <span className="quien">
          {usr.nombre}
          <small>Cajero</small>
        </span>
        <button className="btn-salir" onClick={salir}>
          Salir
        </button>
      </header>
      <main className="contenido">
        <CajaPant />
      </main>
    </div>
  );
}

// ---------- Admin: menú lateral con todas las secciones ----------
function Admin({ usr, salir }: { usr: Usr; salir: () => void }) {
  const [s, setS] = useState<Secc>("dash"); // el admin empieza en el Dashboard

  return (
    <div className="app admin">
      <aside className="lateral">
        <div className="logo">Contrex</div>

        <nav>
          {SECC.map((x) => (
            <button key={x.id} className={s === x.id ? "activo" : ""} onClick={() => setS(x.id)}>
              <span className="ico">{x.ico}</span>
              {x.t}
            </button>
          ))}
        </nav>

        <div className="pie">
          <span className="quien">
            {usr.nombre}
            <small>Administrador</small>
          </span>
          <button className="btn-salir" onClick={salir}>
            Salir
          </button>
        </div>
      </aside>

      <main className="contenido">
        {s === "dash" && <Pronto t="Dashboard" d="Ventas del día, ganancia, productos más vendidos y alertas de stock." />}
        {s === "caja" && <CajaPant />}
        {s === "ventas" && <Pronto t="Ventas" d="Historial de tickets, detalle de cada venta y reimpresión." />}
        {s === "inv" && <Inventario />}
        {s === "prov" && <Pronto t="Proveedores" d="Catálogo de proveedores y registro de compras que suben el stock." />}
        {s === "rep" && <Pronto t="Reportes" d="Corte de caja, ventas por periodo y por cajero, exportar a Excel." />}
        {s === "usr" && <Usuarios />}
      </main>
    </div>
  );
}
