import { useEffect, useState } from "react";
import { Sesion as ses } from "../bindings/contrex";
import type { Usr } from "../bindings/contrex/models";
import { msg } from "./util";
import "./Inventario.css";

// Pantalla de usuarios (solo la ve el administrador)
export default function Usuarios() {
  const [lista, setLista] = useState<Usr[]>([]);
  const [nombre, setNombre] = useState("");
  const [usuario, setUsuario] = useState("");
  const [clave, setClave] = useState("");
  const [rol, setRol] = useState("cajero");
  const [aviso, setAviso] = useState<{ ok: boolean; t: string } | null>(null);

  const cargar = () =>
    ses
      .Usuarios()
      .then((r) => setLista(r ?? []))
      .catch((e) => setAviso({ ok: false, t: msg(e) }));

  useEffect(() => {
    cargar();
  }, []);

  async function crear(e: React.FormEvent) {
    e.preventDefault();
    try {
      const u = await ses.Crear(nombre, usuario, clave, rol);
      setAviso({ ok: true, t: `Usuario "${u.usuario}" creado` });
      setNombre("");
      setUsuario("");
      setClave("");
      cargar();
    } catch (e) {
      setAviso({ ok: false, t: msg(e) });
    }
  }

  return (
    <div className="inv">
      <section className="lista">
        <div className="tabla">
          <table>
            <thead>
              <tr>
                <th>Nombre</th>
                <th>Usuario</th>
                <th>Rol</th>
              </tr>
            </thead>
            <tbody>
              {lista.map((u) => (
                <tr key={u.id}>
                  <td>{u.nombre}</td>
                  <td>{u.usuario}</td>
                  <td>{u.rol === "admin" ? "👑 Administrador" : "Cajero"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <form className="form" onSubmit={crear}>
        <h2>Nuevo usuario</h2>
        <label>
          Nombre
          <input value={nombre} onChange={(e) => setNombre(e.target.value)} />
        </label>
        <label>
          Usuario (para iniciar sesión)
          <input value={usuario} onChange={(e) => setUsuario(e.target.value)} />
        </label>
        <label>
          Contraseña (mínimo 6 caracteres)
          <input type="password" value={clave} onChange={(e) => setClave(e.target.value)} />
        </label>
        <label>
          Rol
          <select value={rol} onChange={(e) => setRol(e.target.value)}>
            <option value="cajero">Cajero: solo cobra</option>
            <option value="admin">Administrador: todo</option>
          </select>
        </label>

        {aviso && <div className={aviso.ok ? "ok" : "error"}>{aviso.t}</div>}

        <button type="submit" className="guardar">
          Crear usuario
        </button>
      </form>
    </div>
  );
}
