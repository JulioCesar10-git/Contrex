import { useEffect, useState } from "react";
import { Inventario as api, Proveedores as provApi } from "../bindings/contrex";
import type { Prod, Prov } from "../bindings/contrex/models";
import { $, aCent, aPesos, msg } from "./util";
import "./Inventario.css";

export const CATEGORIAS = [
  "Abarrotes",
  "Bebidas",
  "Botanas",
  "Dulcería",
  "Lácteos",
  "Panadería",
  "Carnes y embutidos",
  "Frutas y verduras",
  "Limpieza",
  "Higiene personal",
  "Mascotas",
  "Otros",
];

const POR_PAG = 12; // tarjetas por pagina

// ---- Caducidad: se guarda "AAAA-MM" ----
const mesActual = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
};
const sumarMeses = (am: string, n: number) => {
  const [a, m] = am.split("-").map(Number);
  const d = new Date(a, m - 1 + n, 1);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
};
const aMMAAAA = (am: string) => am.split("-").reverse().join("/");

// "caducado" si ya pasó el mes; "pronto" si caduca en los próximos 2 meses
const estadoCad = (c: string) => {
  if (!c) return "";
  const hoy = mesActual();
  if (c < hoy) return "caducado";
  if (c <= sumarMeses(hoy, 2)) return "pronto";
  return "";
};

// Lee el archivo elegido como texto
function leer(f: File): Promise<string> {
  return new Promise((ok, mal) => {
    const r = new FileReader();
    r.onload = () => ok(r.result as string);
    r.onerror = () => mal(new Error("no se pudo abrir el archivo"));
    r.readAsDataURL(f);
  });
}

// Carga ese texto en una imagen para poder dibujarla
function cargar(src: string): Promise<HTMLImageElement> {
  return new Promise((ok, mal) => {
    const img = new Image();
    img.onload = () => ok(img);
    img.onerror = () =>
      mal(new Error("formato no compatible. Guarda la imagen como PNG o JPG (las de internet a veces son AVIF o WebP)"));
    img.src = src;
  });
}

// Achica la foto a 320x320 (fondo blanco) para que pese poco en la base de datos
export async function achicar(f: File): Promise<string> {
  const img = await cargar(await leer(f));

  const lado = 320;
  const c = document.createElement("canvas");
  c.width = c.height = lado;
  const ctx = c.getContext("2d")!;
  ctx.fillStyle = "#fff"; // las PNG transparentes quedan con fondo blanco
  ctx.fillRect(0, 0, lado, lado);
  const k = Math.min(lado / img.width, lado / img.height); // que quepa completa
  const w = img.width * k;
  const h = img.height * k;
  ctx.drawImage(img, (lado - w) / 2, (lado - h) / 2, w, h);

  return c.toDataURL("image/jpeg", 0.82);
}

// ---- Formulario (todo como texto; se convierte al guardar) ----
type Form = {
  id: number;
  codigo: string;
  nombre: string;
  categoria: string;
  marca: string;
  caducidad: string;
  imagen: string;
  precio: string;
  costo: string;
  stock: string;
  minimo: string;
  proveedor: string; // ID como texto ("0" = sin proveedor)
};

const vacio: Form = {
  id: 0, codigo: "", nombre: "", categoria: "Abarrotes", marca: "", caducidad: "",
  imagen: "", precio: "", costo: "", stock: "0", minimo: "0", proveedor: "0",
};

const aForm = (p: Prod): Form => ({
  id: p.id,
  codigo: p.codigo,
  nombre: p.nombre,
  categoria: p.categoria || "Otros",
  marca: p.marca,
  caducidad: p.caducidad,
  imagen: p.imagen,
  precio: aPesos(p.precio),
  costo: aPesos(p.costo),
  stock: String(p.stock),
  minimo: String(p.minimo),
  proveedor: String(p.proveedor),
});

export default function Inventario() {
  const [todos, setTodos] = useState<Prod[]>([]);
  const [txt, setTxt] = useState("");
  const [verFiltros, setVerFiltros] = useState(false);
  const [cat, setCat] = useState(""); // "" = todas
  const [soloBajos, setSoloBajos] = useState(false);
  const [soloCad, setSoloCad] = useState(false);
  const [orden, setOrden] = useState("nombre");
  const [pag, setPag] = useState(0);
  const [f, setF] = useState<Form | null>(null); // null = ventana cerrada
  const [provs, setProvs] = useState<Prov[]>([]);

  const cargar = () => api.Buscar("").then((r) => setTodos(r ?? []));

  useEffect(() => {
    cargar();
    provApi.Lista().then((r) => setProvs(r ?? []));
  }, []);

  // ID -> nombre del proveedor, para mostrarlo en las tarjetas
  const nomProv = new Map(provs.map((p) => [p.id, p.nombre]));

  // Al cambiar la búsqueda o un filtro, regresa a la primera pagina
  useEffect(() => setPag(0), [txt, cat, soloBajos, soloCad, orden]);

  // ---- Filtrar y ordenar aquí mismo (los productos ya están en memoria) ----
  const t = txt.trim().toLowerCase();
  const lista = todos
    .filter((p) => !t || `${p.nombre} ${p.codigo} ${p.marca}`.toLowerCase().includes(t))
    .filter((p) => !cat || p.categoria === cat)
    .filter((p) => !soloBajos || p.bajo)
    .filter((p) => !soloCad || estadoCad(p.caducidad) !== "")
    .sort((a, b) =>
      orden === "precio" ? b.precio - a.precio : orden === "stock" ? a.stock - b.stock : a.nombre.localeCompare(b.nombre),
    );

  const paginas = Math.max(1, Math.ceil(lista.length / POR_PAG));
  const visibles = lista.slice(pag * POR_PAG, (pag + 1) * POR_PAG);
  const nBajos = todos.filter((p) => p.bajo).length;
  const nCat = new Set(todos.map((p) => p.categoria || "Otros")).size;
  const hayFiltros = cat || soloBajos || soloCad || orden !== "nombre";

  return (
    <div className="pv">
      {/* ---------- Buscador y botones ---------- */}
      <div className="pv-top">
        <label className="pv-buscar">
          <svg viewBox="0 0 24 24">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-4-4" />
          </svg>
          <input value={txt} onChange={(e) => setTxt(e.target.value)} placeholder="Buscar por nombre, código o marca" />
        </label>
        <button className="pv-btn" onClick={() => setF(vacio)}>
          + Añadir
        </button>
        <button className={"pv-btn" + (verFiltros || hayFiltros ? " on" : "")} onClick={() => setVerFiltros(!verFiltros)}>
          <svg viewBox="0 0 24 24">
            <path d="M3 5h18l-7 8v6l-4-2v-4z" />
          </svg>
          Filtros
        </button>
      </div>

      {verFiltros && (
        <div className="pv-filtros">
          <select value={cat} onChange={(e) => setCat(e.target.value)}>
            <option value="">Todas las categorías</option>
            {CATEGORIAS.map((c) => (
              <option key={c}>{c}</option>
            ))}
          </select>
          <select value={orden} onChange={(e) => setOrden(e.target.value)}>
            <option value="nombre">Ordenar por nombre</option>
            <option value="precio">Precio: mayor a menor</option>
            <option value="stock">Existencias: menor a mayor</option>
          </select>
          <button className={"pv-chip" + (soloBajos ? " on" : "")} onClick={() => setSoloBajos(!soloBajos)}>
            Stock bajo
          </button>
          <button className={"pv-chip" + (soloCad ? " on" : "")} onClick={() => setSoloCad(!soloCad)}>
            Caducados / por caducar
          </button>
          {hayFiltros && (
            <button
              className="pv-limpiar"
              onClick={() => {
                setCat("");
                setSoloBajos(false);
                setSoloCad(false);
                setOrden("nombre");
              }}
            >
              Quitar filtros
            </button>
          )}
        </div>
      )}

      {/* ---------- Resumen ---------- */}
      <div className="pv-resumen">
        <h2>Productos de la tienda</h2>
        <span className="pv-pill">
          {todos.length} productos · {nCat} categorías
        </span>
        {nBajos > 0 && <span className="pv-pill alerta">{nBajos} con stock bajo</span>}
        {lista.length !== todos.length && <span className="pv-mostrando">Mostrando {lista.length}</span>}
      </div>

      {/* ---------- Tarjetas ---------- */}
      <div className="pv-grid">
        {visibles.map((p) => {
          const cad = estadoCad(p.caducidad);
          return (
            <button key={p.id} className="pv-card" onClick={() => setF(aForm(p))}>
              <div className="pv-foto">
                {p.imagen ? <img src={p.imagen} alt="" /> : <SinFoto />}
                <div className="pv-badges">
                  {p.bajo && <span className="b-rojo">Stock bajo</span>}
                  {cad === "caducado" && <span className="b-rojo oscuro">Caducado</span>}
                  {cad === "pronto" && <span className="b-ambar">Por caducar</span>}
                </div>
              </div>
              <div className="pv-info">
                <div className="pv-fila">
                  <span className="pv-cat">{p.categoria || "Otros"}</span>
                  <strong>{$(p.precio)}</strong>
                </div>
                <h3>{p.nombre}</h3>
                {p.marca && <small className="pv-marca">{p.marca}</small>}
                {p.proveedor > 0 && <small className="pv-marca">🚚 {nomProv.get(p.proveedor)}</small>}
                <small>
                  En almacén: <b className={p.bajo ? "rojo" : ""}>{p.stock} pz</b>
                </small>
                <small className={cad === "caducado" ? "rojo" : cad === "pronto" ? "ambar" : ""}>
                  {p.caducidad ? `Caducidad: ${aMMAAAA(p.caducidad)}` : "No caduca"}
                </small>
              </div>
            </button>
          );
        })}
      </div>

      {lista.length === 0 && (
        <p className="pv-vacio">
          {todos.length === 0 ? "Todavía no hay productos. Usa “+ Añadir” para dar de alta el primero." : "Ningún producto coincide con la búsqueda."}
        </p>
      )}

      {/* ---------- Páginas ---------- */}
      {paginas > 1 && (
        <div className="pv-pags">
          <button disabled={pag === 0} onClick={() => setPag(pag - 1)}>
            ‹
          </button>
          {Array.from({ length: paginas }, (_, i) => (
            <button key={i} className={i === pag ? "on" : ""} onClick={() => setPag(i)}>
              {i + 1}
            </button>
          ))}
          <button disabled={pag === paginas - 1} onClick={() => setPag(pag + 1)}>
            ›
          </button>
        </div>
      )}

      {f && (
        <Ventana
          inicial={f}
          provs={provs}
          cerrar={() => setF(null)}
          guardado={() => {
            setF(null);
            cargar();
          }}
        />
      )}
    </div>
  );
}

function SinFoto() {
  return (
    <svg className="pv-sinfoto" viewBox="0 0 24 24">
      <rect x="3" y="4" width="18" height="16" rx="2" />
      <circle cx="9" cy="10" r="2" />
      <path d="M3 18l5-5 4 4 3-3 6 6" />
    </svg>
  );
}

// ---------- Ventana para añadir o editar ----------
function Ventana({
  inicial,
  provs,
  cerrar,
  guardado,
}: {
  inicial: Form;
  provs: Prov[];
  cerrar: () => void;
  guardado: () => void;
}) {
  const [f, setF] = useState<Form>(inicial);
  const [err, setErr] = useState("");
  const nuevo = f.id === 0;

  // Esc cierra la ventana
  useEffect(() => {
    const tecla = (e: KeyboardEvent) => e.key === "Escape" && cerrar();
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  }, []);

  const campo = (k: keyof Form) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
    setF({ ...f, [k]: e.target.value });

  // Botones − y + : suman "paso" al número del campo (sin bajar de 0)
  const sumar = (k: "precio" | "stock", paso: number) => {
    const v = Math.max(0, (parseFloat(f[k]) || 0) + paso);
    setF({ ...f, [k]: k === "precio" ? v.toFixed(2) : String(v) });
  };

  async function elegirFoto(e: React.ChangeEvent<HTMLInputElement>) {
    const archivo = e.target.files?.[0];
    if (!archivo) return;
    try {
      setF({ ...f, imagen: await achicar(archivo) });
    } catch (e) {
      setErr("No se pudo leer la imagen: " + msg(e));
    }
  }

  async function guardar(e: React.FormEvent) {
    e.preventDefault();
    try {
      await api.Guardar({
        id: f.id,
        codigo: f.codigo,
        nombre: f.nombre,
        categoria: f.categoria,
        marca: f.marca,
        caducidad: f.caducidad,
        imagen: f.imagen,
        precio: aCent(f.precio),
        costo: aCent(f.costo),
        stock: parseInt(f.stock, 10) || 0,
        minimo: parseInt(f.minimo, 10) || 0,
        proveedor: Number(f.proveedor),
        bajo: false, 
      });
      guardado();
    } catch (e) {
      setErr(msg(e));
    }
  }

  const margen = aCent(f.precio) - aCent(f.costo);

  return (
    <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && cerrar()}>
      <form className="pv-ventana" onSubmit={guardar}>
        <button type="button" className="pv-atras" onClick={cerrar} title="Regresar (Esc)">
          <svg viewBox="0 0 24 24">
            <path d="M10 6l-6 6 6 6M4 12h11a5 5 0 0 1 5 5v1" />
          </svg>
        </button>
        <header>
          <h2>{nuevo ? "Añadir producto" : "Editar producto"}</h2>
          <p>{nuevo ? "Ingresa los datos:" : "Modifica los datos:"}</p>
        </header>

        <div className="pv-cuerpo">
          {/* Foto */}
          <div className="pv-col-foto">
            <label className="pv-subir" title="Elegir foto">
              {f.imagen ? <img src={f.imagen} alt="" /> : <SinFoto />}
              <span>{f.imagen ? "Cambiar foto" : "Agregar foto"}</span>
              <input type="file" accept="image/*" onChange={elegirFoto} hidden />
            </label>
            {f.imagen && (
              <button type="button" className="pv-quitar" onClick={() => setF({ ...f, imagen: "" })}>
                Quitar foto
              </button>
            )}
          </div>

          {/* Datos */}
          <div className="pv-campos">
            <label className="ancho">
              Nombre
              <input value={f.nombre} onChange={campo("nombre")} placeholder="Nombre del producto" autoFocus />
            </label>
            <label>
              Categoría
              <select value={f.categoria} onChange={campo("categoria")}>
                {CATEGORIAS.map((c) => (
                  <option key={c}>{c}</option>
                ))}
              </select>
            </label>
            <label>
              Marca
              <input value={f.marca} onChange={campo("marca")} placeholder="Ej. Sabritas" />
            </label>
            <label>
              Código de barras
              <input value={f.codigo} onChange={campo("codigo")} placeholder="7 501 055 300 075" />
            </label>
            <label>
              <span>
                Caducidad <small>(vacío = no caduca)</small>
              </span>
              <input type="month" value={f.caducidad} onChange={campo("caducidad")} />
            </label>
            <label className="ancho">
              Proveedor
              <select value={f.proveedor} onChange={campo("proveedor")}>
                <option value="0">Sin proveedor</option>
                {provs.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.nombre}
                  </option>
                ))}
              </select>
            </label>
          </div>
        </div>

        {/* Números */}
        <div className="pv-nums">
          <label>
            Precio de venta
            <div className="pv-paso">
              <button type="button" onClick={() => sumar("precio", -1)}>−</button>
              <input type="number" step="0.01" min={0} value={f.precio} onChange={campo("precio")} placeholder="$ 0.00" />
              <button type="button" onClick={() => sumar("precio", 1)}>+</button>
            </div>
          </label>
          <label>
            Costo
            <input type="number" step="0.01" min={0} value={f.costo} onChange={campo("costo")} placeholder="$ 0.00" />
          </label>
          <label>
            Existencias
            <div className="pv-paso">
              <button type="button" onClick={() => sumar("stock", -1)}>−</button>
              <input type="number" min={0} value={f.stock} onChange={campo("stock")} />
              <button type="button" onClick={() => sumar("stock", 1)}>+</button>
            </div>
          </label>
          <label>
            Stock mínimo
            <input type="number" min={0} value={f.minimo} onChange={campo("minimo")} />
          </label>
        </div>

        <div className={"pv-ganancia" + (margen < 0 ? " neg" : "")}>
          Ganancia por pieza: <strong>{$(margen)}</strong>
        </div>

        {err && <div className="pv-error">{err}</div>}

        <footer>
          <button type="button" className="pv-cancelar" onClick={cerrar}>
            Cancelar
          </button>
          <button type="submit" className="pv-guardar">
            {nuevo ? "Añadir producto" : "Guardar cambios"}
          </button>
        </footer>
      </form>
    </div>
  );
}
