//  Eto es para las secciones que todavia no estan hechas :)
export default function Pronto({ t, d }: { t: string; d: string }) {
    return (
        <div className="pronto">
            <h2>{t}</h2>
            <p>{d}</p>
            <span>Todavia no esta listo</span>
        </div>
    );
}