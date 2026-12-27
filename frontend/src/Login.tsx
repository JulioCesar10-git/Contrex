import { useEffect, useState, type ReactNode } from "react";
import { Sesion as ses } from "../bindings/contrex";
import type { Usr } from "../bindings/contrex/models";
import { msg } from "./util";
import "./Login.css";

// Iconos de línea para el fondo 
const ICONOS: Record<string, ReactNode> = {
  carrito: (
    <>
      <circle cx="9" cy="20" r="1.5" />
      <circle cx="18" cy="20" r="1.5" />
      <path d="M2 3h3l2.6 12.2h11.2l2.2-8.2H6.3" />
    </>
  ),
  codigo: <path d="M4 5v14M7 5v14M9.5 5v14M13 5v14M15.5 5v14M20 5v14M3 3h2M19 3h2M3 21h2M19 21h2" />,
  ticket: (
    <>
      <path d="M6 2h12v20l-3-2-3 2-3-2-3 2z" />
      <path d="M9 7h6M9 11h6M9 15h4" />
    </>
  ),
  caja: (
    <>
      <path d="M3 7l9-4 9 4v10l-9 4-9-4z" />
      <path d="M3 7l9 4 9-4M12 11v10" />
    </>
  ),
  etiqueta: (
    <>
      <path d="M3 12V3h9l9 9-9 9z" />
      <circle cx="7.5" cy="7.5" r="1.5" />
    </>
  ),
  camion: (
    <>
      <path d="M1 5h13v11H1zM14 9h4.5l3.5 3.5V16h-8z" />
      <circle cx="5.5" cy="18" r="2" />
      <circle cx="17.5" cy="18" r="2" />
    </>
  ),
  billete: (
    <>
      <rect x="2" y="6" width="20" height="12" rx="2" />
      <circle cx="12" cy="12" r="3" />
      <path d="M6 9v6M18 9v6" />
    </>
  ),
  grafica: <path d="M3 3v18h18M7 15l4-4 3 3 6-7" />,

  bolsa: <path d="M5 8h14l1 13H4zM9 10V6a3 3 0 0 1 6 0v4" />,
  tarjeta: <path d="M3 5h18v14H3zM3 10h18M6 15h4" />,
  moneda: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M15 9c-.5-1-1.6-1.5-3-1.5-1.7 0-3 .8-3 2s1.3 1.7 3 2.2 3 1 3 2.3-1.3 2.3-3 2.3c-1.4 0-2.5-.6-3-1.6M12 5.5v2M12 16.5v2" />
    </>
  ),
  tienda: <path d="M3 9l1.5-5h15L21 9zM4 9v11h16V9M9 20v-6h6v6" />,
  calculadora: <path d="M5 2h14v20H5zM8 6h8v3H8zM8 13h1M12 13h1M16 13h0M8 17h1M12 17h1M16 17h0" />,
  impresora: <path d="M6 9V3h12v6M6 18H3v-9h18v9h-3M6 14h12v7H6z" />,
  porciento: (
    <>
      <circle cx="7" cy="7" r="3" />
      <circle cx="17" cy="17" r="3" />
      <path d="M19 5L5 19" />
    </>
  ),
  reloj: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 7v5l3 2" />
    </>
  ),
};

// Dónde va cada icono
const FONDO = [
  { i: "carrito", x: 6, y: 8, s: 150, r: -8 },
  { i: "codigo", x: 33, y: 4, s: 120, r: 0 },
  { i: "ticket", x: 62, y: 3, s: 120, r: 12 },
  { i: "etiqueta", x: 85, y: 7, s: 140, r: 0 },
  { i: "billete", x: 3, y: 42, s: 140, r: -10 },
  { i: "grafica", x: 88, y: 42, s: 130, r: 0 },
  { i: "caja", x: 8, y: 76, s: 140, r: 8 },
  { i: "camion", x: 84, y: 76, s: 150, r: 0 },
  { i: "reloj", x: 47, y: 6, s: 100, r: 0, ext: true },
  { i: "bolsa", x: 10, y: 24, s: 120, r: 8, ext: true },
  { i: "tarjeta", x: 82, y: 24, s: 120, r: -10, ext: true },
  { i: "moneda", x: 10, y: 59, s: 110, r: 0, ext: true },
  { i: "tienda", x: 82, y: 59, s: 120, r: 0, ext: true },
  { i: "calculadora", x: 26, y: 83, s: 115, r: -8, ext: true },
  { i: "porciento", x: 47, y: 85, s: 100, r: 0, ext: true },
  { i: "impresora", x: 66, y: 83, s: 120, r: 8, ext: true },
];

function Fondo() {
  return (
    <div className="fondo" aria-hidden>
      {FONDO.map((f) => (
        <svg
          key={f.i}
          className={f.ext ? "extra" : ""}
          viewBox="0 0 24 24"
          style={{ left: `${f.x}%`, top: `${f.y}%`, width: f.s, height: f.s, rotate: `${f.r}deg` }}
        >
          {ICONOS[f.i]}
        </svg>
      ))}
    </div>
  );
}

// Logo de Contrex
function Logo() {
  return (
    <div className="logo-c">
      <svg viewBox="0 0 120 90" width="130">
        <defs>
          <linearGradient id="gl" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stopColor="#34d399" />
            <stop offset="1" stopColor="#065f46" />
          </linearGradient>
        </defs>
        <path d="M18 10h62l28 35-28 35H18a8 8 0 0 1-8-8V18a8 8 0 0 1 8-8z" fill="url(#gl)" />
        <circle cx="88" cy="45" r="6" fill="#f0f8f5" />
        <path d="M24 26v38M30 26v38M34 26v38M40 26v38M46 26v38M50 26v38M57 26v38M63 26v38"
          stroke="#f0f8f5" strokeWidth="3" />
      </svg>
      <span>
        <b>CON</b>TREX
      </span>
      <small>Punto de venta</small>
    </div>
  );
}

// Pantalla de entrada
export default function Login({ onEntrar }: { onEntrar: (u: Usr) => void }) {
  const [ini, setIni] = useState<boolean | null>(null); // null = cargando
  const [nombre, setNombre] = useState("");
  const [usuario, setUsuario] = useState("");
  const [clave, setClave] = useState("");
  const [clave2, setClave2] = useState("");
  const [ver, setVer] = useState(false)
  const [err, setErr] = useState("");
  const [nota, setNota] = useState("");
  const [cargando, setCargando] = useState(false);

  useEffect(() => {
    ses.Inicial().then(setIni).catch((e) => setErr(msg(e)));
  }, []);

  async function enviar(e: React.FormEvent) {
    e.preventDefault();
    setErr("");
    if (ini && clave !== clave2) return setErr("Las contraseñas no coinciden");

    setCargando(true); // bcrypt tarda un poquito a propósito
    try {
      const u = ini ? await ses.Configurar(nombre, usuario, clave) : await ses.Entrar(usuario, clave);
      onEntrar(u);
    } catch (e) {
      setErr(msg(e));
      setClave("");
    }
    setCargando(false);
  }

  return (
    <div className="login">
      <Fondo />

      <div className="tarjetas">
        <div className="panel-logo">
          <Logo />
        </div>

        {ini !== null && (
          <form className="panel-form" onSubmit={enviar}>
            <h1>{ini ? "Primer inicio" : "Iniciar sesión"}</h1>
            <p className="sub">{ini ? "Crea la cuenta del administrador:" : "Ingrese sus datos:"}</p>

            {ini && (
              <label>
                Nombre completo
                <input value={nombre} onChange={(e) => setNombre(e.target.value)} placeholder="Juan Pérez" autoFocus />
              </label>
            )}
            <label>
              Usuario
              <input
                value={usuario}
                onChange={(e) => setUsuario(e.target.value)}
                placeholder="ejemplo: jperez"
                autoFocus={!ini}
              />
            </label>
            <label>
              Contraseña
              <div className="lg-clave">
                <input
                  type={ver ? "text" : "password"}
                  value={clave}
                  onChange={(e) => setClave(e.target.value)}
                />
                <button
                  type="button"
                  className="lg-ojo"
                  onClick={() => setVer(!ver)}
                  title={ver ? "Ocultar contraseña" : "Ver contraseña"}
                >
                  <svg viewBox="0 0 24 24">
                    <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" />
                    <circle cx="12" cy="12" r="3" />
                    {ver && <path d="M4 4l16 16" />}
                  </svg>
                </button>
              </div>
            </label>
            {ini && (
              <label>
                Repite la contraseña
                <input
                  type={ver ? "text": "password"}
                  value={clave2}
                  onChange={(e) => setClave2(e.target.value)}
                  placeholder="Mínimo 6 caracteres"
                />
              </label>
            )}

            {err && <div className="error">{err}</div>}

            <hr />

            <button type="submit" disabled={cargando || !usuario || !clave}>
              {cargando ? "Verificando..." : ini ? "Crear administrador" : "Iniciar sesión"}
            </button>

            {!ini && (
              <button
                type="button"
                className="olvide"
                onClick={() => setNota("Pide al administrador que te asigne una contraseña nueva.")}
              >
                Olvidé mi contraseña
              </button>
            )}
            {nota && <p className="nota">{nota}</p>}
          </form>
        )}
      </div>
    </div>
  );
}
