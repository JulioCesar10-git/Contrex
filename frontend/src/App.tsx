import { useState } from "react";
import Caja from "./Caja";
import Inventario from "./Inventario";
import "./App.css";

type Vista = "caja" | "inventario";

export default function App() {
  const [vista, setVista] = useState<Vista>("caja");

  return (
    <div className="app">
      <nav className="menu">
        <span className="logo">Contrex</span>
        <button className={vista === "caja" ? "activo" : ""} onClick={() => setVista("caja")}>
          🛒 Caja
        </button>
        <button className={vista === "inventario" ? "activo" : ""} onClick={() => setVista("inventario")}>
          📦 Inventario
        </button>
      </nav>

      <main className="contenido">
        {vista === "caja" ? <Caja /> : <Inventario /> }
      </main>
    </div>
  );
}
