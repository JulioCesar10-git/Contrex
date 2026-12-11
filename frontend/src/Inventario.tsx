import { useEffect, useState } from "react";
import { Inventario as api } from "../bindings/contrex";
import type { Prod } from "../bindings/contrex/models";
import { $, aCent, aPesos, msg } from "./util";
import "./Inventario.css";

// El formulario guarda texto (lo que se escribe); se convierte al guardar.
type Form = {
  id: number;
  codigo: string;
  nombre: string;
  precio: string;
  costo: string;
  stock: string;
  minimo: string;
};

const nuevo: Form = { id: 0, codigo: "", nombre: "", precio: "", costo: "", stock: "0", minimo: "0" };

const aForm = (p: Prod): Form => ({
  id: p.id,
  codigo: p.codigo,
  nombre: p.nombre,
  precio: aPesos(p.precio),
  costo: aPesos(p.costo),
  stock: String(p.stock),
  minimo: String(p.minimo),
});

export default function Inventario() {
  const [txt, setTxt] = useState("");
  const [soloBajos, setSoloBajos] = useState(false);
  const [lista, setLista] = useState<Prod[]>([]);
  const [f, setF] = useState<Form>(nuevo);
  const [aviso, setAviso] = useState<{ ok: boolean; t: string } | null>(null);

  // Carga la lista. Se llama al escribir en el buscador y después de guardar.
  async function cargar() {
    try {
      const r = soloBajos ? await api.Bajos() : await api.Buscar(txt);
      setLista(r ?? []);
    } catch (e) {
      setAviso({ ok: false, t: msg(e) });
    }
  }

  // Busca 200 ms después de dejar de escribir (no en cada tecla).
  useEffect(() => {
    const t = setTimeout(cargar, 200);
    return () => clearTimeout(t);
  }, [txt, soloBajos]);

  // Los avisos se borran solos.
  useEffect(() => {
    if (!aviso) return;
    const t = setTimeout(() => setAviso(null), 3000);
    return () => clearTimeout(t);
  }, [aviso]);

  // Cambia un campo del formulario: campo("nombre") regresa la función onChange.
  const campo = (k: keyof Form) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setF({ ...f, [k]: e.target.value });

  async function guardar(e: React.FormEvent) {
    e.preventDefault();
    try {
      const p = await api.Guardar({
        id: f.id,
        codigo: f.codigo,
        nombre: f.nombre,
        precio: aCent(f.precio),
        costo: aCent(f.costo),
        stock: parseInt(f.stock, 10) || 0,
        minimo: parseInt(f.minimo, 10) || 0,
        bajo: false, // lo calcula Go
      });
      setAviso({ ok: true, t: f.id ? "Producto actualizado" : "Producto creado" });
      setF(aForm(p));
      cargar();
    } catch (e) {
      setAviso({ ok: false, t: msg(e) });
    }
  }

  const margen = aCent(f.precio) - aCent(f.costo);

  return (
    <div className="inv">
      {/* ------- Izquierda: lista ------- */}
      <section className="lista">
        <div className="filtros">
          <input
            value={txt}
            onChange={(e) => setTxt(e.target.value)}
            placeholder="Buscar por nombre o código..."
            disabled={soloBajos}
          />
          <label className="chk">
            <input type="checkbox" checked={soloBajos} onChange={(e) => setSoloBajos(e.target.checked)} />
            Solo stock bajo
          </label>
        </div>

        <div className="tabla">
          <table>
            <thead>
              <tr>
                <th>Producto</th>
                <th className="num">Precio</th>
                <th className="num">Stock</th>
                <th className="num">Mínimo</th>
              </tr>
            </thead>
            <tbody>
              {lista.map((p) => (
                <tr key={p.id} className={p.id === f.id ? "sel" : ""} onClick={() => setF(aForm(p))}>
                  <td>
                    {p.nombre}
                    <small>{p.codigo}</small>
                  </td>
                  <td className="num">{$(p.precio)}</td>
                  <td className="num">
                    {p.bajo ? <span className="bajo">{p.stock}</span> : p.stock}
                  </td>
                  <td className="num">{p.minimo}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {lista.length === 0 && <p className="vacio">No hay productos</p>}
        </div>
      </section>

      {/* ------- Derecha: formulario ------- */}
      <form className="form" onSubmit={guardar}>
        <h2>{f.id ? "Editar producto" : "Nuevo producto"}</h2>

        <label>
          Código de barras
          <input value={f.codigo} onChange={campo("codigo")} autoFocus />
        </label>
        <label>
          Nombre
          <input value={f.nombre} onChange={campo("nombre")} />
        </label>

        <div className="dos">
          <label>
            Precio de venta
            <input type="number" step="0.01" min={0} value={f.precio} onChange={campo("precio")} placeholder="0.00" />
          </label>
          <label>
            Costo
            <input type="number" step="0.01" min={0} value={f.costo} onChange={campo("costo")} placeholder="0.00" />
          </label>
        </div>

        <div className={"margen" + (margen < 0 ? " neg" : "")}>
          Ganancia por pieza: <strong>{$(margen)}</strong>
        </div>

        <div className="dos">
          <label>
            Stock
            <input type="number" min={0} value={f.stock} onChange={campo("stock")} />
          </label>
          <label>
            Stock mínimo
            <input type="number" min={0} value={f.minimo} onChange={campo("minimo")} />
          </label>
        </div>

        {aviso && <div className={aviso.ok ? "ok" : "error"}>{aviso.t}</div>}

        <button type="submit" className="guardar">
          {f.id ? "Guardar cambios" : "Agregar producto"}
        </button>
        <button type="button" className="limpiar" onClick={() => setF(nuevo)}>
          Nuevo
        </button>
      </form>
    </div>
  );
}