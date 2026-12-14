import { useEffect, useState } from "react";
import { Sesion as ses } from "../bindings/contrex";
import type { Usr } from "../bindings/contrex/models";
import { achicar } from "./Inventario";
import { msg } from "./util";
import "./Inventario.css"; // reusa el buscador, los botones y la ventana del inventario
import "./Usuarios.css";

const ROLES = [
  { id: "admin", t: "Administradores", uno: "Administrador" },
  { id: "cajero", t: "Cajeros", uno: "Cajero" },
];

const iniciales = (n: string) =>
  n
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0].toUpperCase())
    .join("");

const verTel = (t: string) => (t.length === 10 ? `${t.slice(0, 3)} ${t.slice(3, 6)} ${t.slice(6)}` : t);

export default function Usuarios() {
  const [lista, setLista] = useState<Usr[]>([]);
  const [yo, setYo] = useState(0); 
  const [txt, setTxt] = useState("");
  const [verFiltros, setVerFiltros] = useState(false);
  const [rol, setRol] = useState(""); // "" = todos
  const [inactivos, setInactivos] = useState(true);
  const [sel, setSel] = useState<Usr | "nuevo" | null>(null); // ventana abierta
  const [err, setErr] = useState("");

  const cargar = () =>
    ses
      .Usuarios()
      .then((r) => setLista(r ?? []))
      .catch((e) => setErr(msg(e)));

  useEffect(() => {
    cargar();
    ses.Actual().then((u) => setYo(u?.id ?? 0));
  }, []);

  const t = txt.trim().toLowerCase();
  const visibles = lista
    .filter((u) => !t || `${u.nombre} ${u.usuario} ${u.correo}`.toLowerCase().includes(t))
    .filter((u) => inactivos || u.activo);

  return (
    <div className="pv">
      {/* ---------- Buscador y botones ---------- */}
      <div className="pv-top">
        <label className="pv-buscar">
          <svg viewBox="0 0 24 24">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-4-4" />
          </svg>
          <input value={txt} onChange={(e) => setTxt(e.target.value)} placeholder="Buscar por nombre, usuario o correo" />
        </label>
        <button className="pv-btn" onClick={() => setSel("nuevo")}>
          + Añadir
        </button>
        <button className={"pv-btn" + (verFiltros || rol || !inactivos ? " on" : "")} onClick={() => setVerFiltros(!verFiltros)}>
          <svg viewBox="0 0 24 24">
            <path d="M3 5h18l-7 8v6l-4-2v-4z" />
          </svg>
          Filtros
        </button>
      </div>

      {verFiltros && (
        <div className="pv-filtros">
          <select value={rol} onChange={(e) => setRol(e.target.value)}>
            <option value="">Todos los puestos</option>
            {ROLES.map((r) => (
              <option key={r.id} value={r.id}>
                {r.t}
              </option>
            ))}
          </select>
          <button className={"pv-chip" + (inactivos ? " on" : "")} onClick={() => setInactivos(!inactivos)}>
            Mostrar desactivados
          </button>
        </div>
      )}

      {err && <div className="pv-error">{err}</div>}

      {/* ---------- Un grupo por puesto ---------- */}
      {ROLES.filter((r) => !rol || r.id === rol).map((r) => {
        const del = visibles.filter((u) => u.rol === r.id);
        return (
          <section key={r.id} className={"us-grupo " + r.id}>
            <h3>
              {r.t} <span>({del.length})</span>
            </h3>
            <div className="us-tarjetas">
              {del.map((u) => (
                <button key={u.id} className={"us-card " + r.id + (u.activo ? "" : " off")} onClick={() => setSel(u)}>
                  {u.id === yo && <span className="us-tu">Tú</span>}
                  {!u.activo && <span className="us-off">Desactivado</span>}
                  <Avatar u={u} />
                  <strong>{u.nombre}</strong>
                  <small>{r.uno}</small>
                  <em>
                    {u.ventas} {u.ventas === 1 ? "venta" : "ventas"} este mes
                  </em>
                </button>
              ))}
              {del.length === 0 && <p className="us-nada">Sin {r.t.toLowerCase()}</p>}
            </div>
          </section>
        );
      })}

      {sel && (
        <Ventana
          u={sel === "nuevo" ? null : sel}
          esYo={sel !== "nuevo" && sel.id === yo}
          cerrar={() => setSel(null)}
          guardado={() => {
            setSel(null);
            cargar();
          }}
        />
      )}
    </div>
  );
}

// Foto, o un círculo con las iniciales si no tiene
function Avatar({ u, grande }: { u: { nombre: string; foto: string; rol: string }; grande?: boolean }) {
  const cls = "us-avatar " + u.rol + (grande ? " grande" : "");
  return u.foto ? <img className={cls} src={u.foto} alt="" /> : <span className={cls}>{iniciales(u.nombre) || "?"}</span>;
}

// ---------- Ventana para añadir o editar ----------
function Ventana({ u, esYo, cerrar, guardado }: { u: Usr | null; esYo: boolean; cerrar: () => void; guardado: () => void }) {
  const nuevo = u === null;
  const [f, setF] = useState({
    nombre: u?.nombre ?? "",
    usuario: u?.usuario ?? "",
    rol: u?.rol ?? "cajero",
    activo: u?.activo ?? true,
    foto: u?.foto ?? "",
    telefono: verTel(u?.telefono ?? ""),
    correo: u?.correo ?? "",
    clave: "",
  });
  const [ver, setVer] = useState(false); // mostrar la contraseña
  const [err, setErr] = useState("");

  useEffect(() => {
    const tecla = (e: KeyboardEvent) => e.key === "Escape" && cerrar();
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  }, []);

  const campo = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
    setF({ ...f, [k]: e.target.value });

  async function elegirFoto(e: React.ChangeEvent<HTMLInputElement>) {
    const a = e.target.files?.[0];
    if (!a) return;
    try {
      setF({ ...f, foto: await achicar(a) });
    } catch (e) {
      setErr("No se pudo leer la imagen: " + msg(e));
    }
  }

  async function guardar(e: React.FormEvent) {
    e.preventDefault();
    try {
      await ses.Guardar({ id: u?.id ?? 0, ...f });
      guardado();
    } catch (e) {
      setErr(msg(e));
    }
  }

  return (
    <div className="pv-fondo" onMouseDown={(e) => e.target === e.currentTarget && cerrar()}>
      <form className="pv-ventana us-ventana" onSubmit={guardar}>
        <button type="button" className="pv-atras" onClick={cerrar} title="Regresar (Esc)">
          <svg viewBox="0 0 24 24">
            <path d="M10 6l-6 6 6 6M4 12h11a5 5 0 0 1 5 5v1" />
          </svg>
        </button>
        <header>
          <h2>{nuevo ? "Añadir usuario" : "Editar usuario"}</h2>
          <p>{nuevo ? "Ingresa los datos:" : "Modifica los datos:"}</p>
        </header>

        <div className="pv-cuerpo us-cuerpo">
          <div className="pv-col-foto">
            <label className="pv-subir us-subir" title="Elegir foto">
              {f.foto ? <img src={f.foto} alt="" /> : <Avatar u={{ ...f, nombre: f.nombre || "?" }} grande />}
              <span>{f.foto ? "Cambiar foto" : "Agregar foto"}</span>
              <input type="file" accept="image/png,image/jpeg" onChange={elegirFoto} hidden />
            </label>
            {f.foto && (
              <button type="button" className="pv-quitar" onClick={() => setF({ ...f, foto: "" })}>
                Quitar foto
              </button>
            )}
          </div>

          <div className="pv-campos">
            <label className="ancho">
              Nombre completo
              <input value={f.nombre} onChange={campo("nombre")} placeholder="Ej. Ana López" autoFocus />
            </label>
            <label>
              <span>
                Usuario <small>(para iniciar sesión)</small>
              </span>
              <input value={f.usuario} onChange={campo("usuario")} placeholder="Ej. ana" />
            </label>
            <label>
              Puesto
              <select value={f.rol} onChange={campo("rol")} disabled={esYo}>
                <option value="cajero">Cajero: solo cobra</option>
                <option value="admin">Administrador: todo</option>
              </select>
            </label>
          </div>
        </div>

        <div className="us-fila">
          <label>
            Número telefónico
            <div className="us-tel">
              <span>🇲🇽 +52</span>
              <input value={f.telefono} onChange={campo("telefono")} placeholder="345 782 2182" inputMode="numeric" />
            </div>
          </label>
          <label>
            Correo electrónico
            <input type="email" value={f.correo} onChange={campo("correo")} placeholder="ejemplo@correo.com" />
          </label>
        </div>

        <div className="us-fila">
          <label>
            {nuevo ? "Contraseña" : "Nueva contraseña (opcional)"}
            <div className="us-clave">
              <input
                type={ver ? "text" : "password"}
                value={f.clave}
                onChange={campo("clave")}
                placeholder={nuevo ? "Mínimo 6 caracteres" : "Dejar en blanco para mantener"}
              />
              <button type="button" onClick={() => setVer(!ver)} title={ver ? "Ocultar" : "Mostrar"}>
                <svg viewBox="0 0 24 24">
                  <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
                  <circle cx="12" cy="12" r="3" />
                  {ver && <path d="M4 4l16 16" />}
                </svg>
              </button>
            </div>
          </label>

          {!nuevo && (
            <label>
              Estado
              <button
                type="button"
                className={"us-switch" + (f.activo ? " on" : "")}
                onClick={() => setF({ ...f, activo: !f.activo })}
                disabled={esYo}
                title={esYo ? "No puedes desactivarte a ti mismo" : ""}
              >
                <i />
                {f.activo ? "Activo: puede iniciar sesión" : "Desactivado: no puede entrar"}
              </button>
            </label>
          )}
        </div>

        {esYo && <p className="us-nota">Esta es tu cuenta: no puedes cambiar tu puesto ni desactivarte.</p>}
        {err && <div className="pv-error">{err}</div>}

        <footer>
          <button type="button" className="pv-cancelar" onClick={cerrar}>
            Cancelar
          </button>
          <button type="submit" className="pv-guardar">
            {nuevo ? "Añadir usuario" : "Guardar cambios"}
          </button>
        </footer>
      </form>
    </div>
  );
}
