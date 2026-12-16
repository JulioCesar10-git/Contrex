import { useEffect, useState } from "react";
import { Proveedores as api } from "../bindings/contrex";
import type { Prov } from "../bindings/contrex/models";
import { CATEGORIAS } from "./Inventario";
import { msg } from "./util";
import "./Inventario.css"; // buscador, botones y ventana 
import "./Ventas.css"; // tabla, botones redondos y confirmación 
import "./Usuarios.css"; // campo de teléfono 
import "./Proveedores.css";

const TIPOS = [...CATEGORIAS.filter((c) => c !== "Otros"), "Varios"];

const verTel = (t: string) => (t.length === 10 ? `${t.slice(0, 3)} ${t.slice(3, 6)} ${t.slice(6)}` : t);

export default function Proveedores() {
  const [lista, setLista] = useState<Prov[]>([]);
  const [txt, setTxt] = useState("");
  const [verFiltros, setVerFiltros] = useState(false);
  const [tipo, setTipo] = useState("");
  const [soloBajos, setSoloBajos] = useState(false);
  const [editar, setEditar] = useState<Prov | "nuevo" | null>(null);
  const [borrar, setBorrar] = useState<Prov | null>(null);
  const [err, setErr] = useState("");

  const cargar = () =>
    api
      .Lista()
      .then((r) => setLista(r ?? []))
      .catch((e) => setErr(msg(e)));

  useEffect(() => {
    cargar();
  }, []);

  async function confirmarBorrar() {
    if (!borrar) return;
    try {
      await api.Borrar(borrar.id);
      setBorrar(null);
      cargar();
    } catch (e) {
      setErr(msg(e));
      setBorrar(null);
    }
  }

  const t = txt.trim().toLowerCase();
  const visibles = lista
    .filter((p) => !t || `${p.nombre} ${p.tipo} ${p.telefono} ${p.colonia} ${p.estado}`.toLowerCase().includes(t))
    .filter((p) => !tipo || p.tipo === tipo)
    .filter((p) => !soloBajos || p.bajos > 0);
  const porPedir = lista.filter((p) => p.bajos > 0).length;

  return (
    <div className="pv">
      <div className="pv-top">
        <label className="pv-buscar">
          <svg viewBox="0 0 24 24">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-4-4" />
          </svg>
          <input value={txt} onChange={(e) => setTxt(e.target.value)} placeholder="Buscar por nombre, tipo, teléfono o colonia" />
        </label>
        <button className="pv-btn" onClick={() => setEditar("nuevo")}>
          + Añadir
        </button>
        <button className={"pv-btn" + (verFiltros || tipo || soloBajos ? " on" : "")} onClick={() => setVerFiltros(!verFiltros)}>
          <svg viewBox="0 0 24 24">
            <path d="M3 5h18l-7 8v6l-4-2v-4z" />
          </svg>
          Filtros
        </button>
      </div>

      {verFiltros && (
        <div className="pv-filtros">
          <select value={tipo} onChange={(e) => setTipo(e.target.value)}>
            <option value="">Todos los tipos</option>
            {TIPOS.map((x) => (
              <option key={x}>{x}</option>
            ))}
          </select>
          <button className={"pv-chip" + (soloBajos ? " on" : "")} onClick={() => setSoloBajos(!soloBajos)}>
            Con productos por resurtir
          </button>
        </div>
      )}

      <div className="vt-titulo">
        <h2>Lista de proveedores</h2>
        <span>
          {porPedir > 0 && <em className="pr-aviso">{porPedir} con productos por resurtir · </em>}
          Total: <b>{lista.length} proveedores</b>
        </span>
      </div>

      {err && <div className="pv-error">{err}</div>}

      <div className="vt-tabla">
        <div className="vt-fila pr-fila vt-enc">
          <span>No.</span>
          <span>Nombre</span>
          <span>Tipo</span>
          <span className="num">Productos</span>
          <span className="num">Por resurtir</span>
          <span>Contacto</span>
          <span />
        </div>
        {visibles.map((p, i) => (
          <div key={p.id} className="vt-fila pr-fila">
            <span className="vt-no">{String(i + 1).padStart(2, "0")}</span>
            <span className="pr-nom">
              <strong>{p.nombre}</strong>
              {(p.colonia || p.estado) && <small>{[p.colonia, p.estado].filter(Boolean).join(", ")}</small>}
            </span>
            <span>{p.tipo && <span className="pv-cat">{p.tipo}</span>}</span>
            <span className="num">{p.productos}</span>
            <span className="num">
              {p.bajos > 0 ? <span className="pr-bajos">{p.bajos}</span> : <span className="tenue">—</span>}
            </span>
            <span className="pr-contacto">
              {p.telefono ? `(+52) ${verTel(p.telefono)}` : <span className="tenue">Sin teléfono</span>}
              {p.correo && <small>{p.correo}</small>}
            </span>
            <span className="vt-acc pr-acc">
              <button className="vt-ico" title="Editar" onClick={() => setEditar(p)}>
                <svg viewBox="0 0 24 24">
                  <path d="M4 20h4L19 9l-4-4L4 16zM13.5 6.5l4 4" />
                </svg>
              </button>
              <button className="vt-ico rojo" title="Eliminar" onClick={() => setBorrar(p)}>
                <svg viewBox="0 0 24 24">
                  <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />
                </svg>
              </button>
            </span>
          </div>
        ))}
        {visibles.length === 0 && (
          <p className="pv-vacio">
            {lista.length === 0 ? "Todavía no hay proveedores. Usa “+ Añadir” para registrar el primero." : "Ningún proveedor coincide."}
          </p>
        )}
      </div>

      {editar && (
        <Ventana
          p={editar === "nuevo" ? null : editar}
          cerrar={() => setEditar(null)}
          guardado={() => {
            setEditar(null);
            cargar();
          }}
        />
      )}

      {borrar && (
        <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && setBorrar(null)}>
          <div className="vt-confirmar">
            <div className="vt-alerta">
              <svg viewBox="0 0 24 24">
                <path d="M1 5h13v11H1zM14 9h4.5l3.5 3.5V16h-8z" />
                <circle cx="5.5" cy="18" r="2" />
                <circle cx="17.5" cy="18" r="2" />
              </svg>
            </div>
            <h3>¿Seguro que quieres eliminar a {borrar.nombre}?</h3>
            <p>
              {borrar.productos === 0
                ? "No tiene productos asignados."
                : `Sus ${borrar.productos} productos NO se borran: se quedarán sin proveedor en el inventario.`}
            </p>
            <div className="vt-botones">
              <button className="pv-cancelar" onClick={() => setBorrar(null)}>
                Cancelar
              </button>
              <button className="vt-btn-rojo" onClick={confirmarBorrar}>
                Eliminar
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

// ---------- Ventana para añadir o editar ----------
function Ventana({ p, cerrar, guardado }: { p: Prov | null; cerrar: () => void; guardado: () => void }) {
  const nuevo = p === null;
  const [f, setF] = useState({
    nombre: p?.nombre ?? "",
    tipo: p?.tipo || "Abarrotes",
    telefono: verTel(p?.telefono ?? ""),
    correo: p?.correo ?? "",
    cp: p?.cp ?? "",
    estado: p?.estado ?? "",
    colonia: p?.colonia ?? "",
    calle: p?.calle ?? "",
    numero: p?.numero ?? "",
  });
  const [colonias, setColonias] = useState<string[]>([]);
  const [manual, setManual] = useState(false); // escribir la colonia a mano
  const [cpEstado, setCpEstado] = useState<"" | "buscando" | "ok" | "error">("");
  const [cpMsg, setCpMsg] = useState("");
  const [err, setErr] = useState("");

  useEffect(() => {
    const tecla = (e: KeyboardEvent) => e.key === "Escape" && cerrar();
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  }, []);

  // Cuando el C.P, tiene 5 digitos, Go consulta la API y llena estado y colonias
  useEffect(() => {
    if (!/^\d{5}$/.test(f.cp)) {
      setColonias([]);
      setCpEstado("");
      return;
    }
    setCpEstado("buscando");
    const id = setTimeout(async () => {
      try {
        const r = await api.CP(f.cp);
        const cols = r.colonias ?? [];
        setColonias(cols);
        setCpEstado("ok");
        setCpMsg(`${cols.length} ${cols.length === 1 ? "colonia" : "colonias"} en ${r.estado}`);
        setManual(f.colonia !== "" && !cols.includes(f.colonia)); // colonia guardada que no viene en la lista
        setF((x) => ({ ...x, estado: r.estado, colonia: x.colonia || (cols.length === 1 ? cols[0] : "") }));
      } catch (e) {
        setColonias([]);
        setManual(true); // sin internet o C.P. raro: se escribe a mano
        setCpEstado("error");
        setCpMsg(msg(e));
      }
    }, 300);
    return () => clearTimeout(id);
  }, [f.cp]);

  const campo = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
    setF({ ...f, [k]: e.target.value });

  async function guardar(e: React.FormEvent) {
    e.preventDefault();
    try {
      await api.Guardar({ id: p?.id ?? 0, ...f, productos: 0, bajos: 0 });
      guardado();
    } catch (e) {
      setErr(msg(e));
    }
  }

  return (
    <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && cerrar()}>
      <form className="pv-ventana pr-ventana" onSubmit={guardar}>
        <button type="button" className="pv-atras" onClick={cerrar} title="Regresar (Esc)">
          <svg viewBox="0 0 24 24">
            <path d="M10 6l-6 6 6 6M4 12h11a5 5 0 0 1 5 5v1" />
          </svg>
        </button>
        <header>
          <h2>{nuevo ? "Añadir proveedor" : "Editar proveedor"}</h2>
          <p>{nuevo ? "Ingresa los datos:" : "Modifica los datos:"}</p>
        </header>

        <div className="pr-cols">
          {/* ---------- Contacto ---------- */}
          <div className="pr-col">
            <h4>Contacto</h4>
            <label>
              Nombre
              <input value={f.nombre} onChange={campo("nombre")} placeholder="Ej. Grupo Bimbo, S.A. de C.V." autoFocus />
            </label>
            <label>
              Tipo de proveedor
              <select value={f.tipo} onChange={campo("tipo")}>
                {TIPOS.map((x) => (
                  <option key={x}>{x}</option>
                ))}
              </select>
            </label>
            <label>
              Número telefónico
              <div className="us-tel">
                <span>🇲🇽 +52</span>
                <input value={f.telefono} onChange={campo("telefono")} placeholder="241 569 5694" inputMode="numeric" />
              </div>
            </label>
            <label>
              Correo electrónico
              <input type="email" value={f.correo} onChange={campo("correo")} placeholder="ventas@proveedor.com" />
            </label>
          </div>

          {/* ---------- Dirección ---------- */}
          <div className="pr-col">
            <h4>Dirección</h4>
            <div className="pr-dos">
              <label>
                Código postal
                <input
                  value={f.cp}
                  onChange={(e) => setF({ ...f, cp: e.target.value.replace(/\D/g, "").slice(0, 5) })}
                  placeholder="90100"
                  inputMode="numeric"
                />
              </label>
              <label>
                Estado
                <input value={f.estado} onChange={campo("estado")} placeholder="Se llena solo" />
              </label>
            </div>
            {cpEstado && <small className={"pr-cp " + cpEstado}>{cpEstado === "buscando" ? "Buscando colonias…" : cpMsg}</small>}

            <label>
              Colonia
              {colonias.length > 0 && !manual ? (
                <select
                  value={f.colonia}
                  onChange={(e) => (e.target.value === "__otra" ? (setManual(true), setF({ ...f, colonia: "" })) : campo("colonia")(e))}
                >
                  <option value="">Elige una colonia…</option>
                  {colonias.map((c) => (
                    <option key={c}>{c}</option>
                  ))}
                  <option value="__otra">Otra (escribirla)…</option>
                </select>
              ) : (
                <div className="pr-colonia">
                  <input
                    value={f.colonia}
                    onChange={campo("colonia")}
                    placeholder={f.cp.length === 5 ? "Escribe la colonia" : "Ingresa un C.P. válido"}
                  />
                  {colonias.length > 0 && (
                    <button type="button" onClick={() => setManual(false)}>
                      Ver lista
                    </button>
                  )}
                </div>
              )}
            </label>
            <div className="pr-num">
              <label>
                Número
                <input value={f.numero} onChange={campo("numero")} placeholder="30" />
              </label>
              <label>
                Calle
                <input value={f.calle} onChange={campo("calle")} placeholder="Nombre de la calle" />
              </label>
            </div>
          </div>
        </div>

        {err && <div className="pv-error">{err}</div>}

        <footer>
          <button type="button" className="pv-cancelar" onClick={cerrar}>
            Cancelar
          </button>
          <button type="submit" className="pv-guardar">
            {nuevo ? "Añadir proveedor" : "Guardar cambios"}
          </button>
        </footer>
      </form>
    </div>
  );
}
