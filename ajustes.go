package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"contrex/internal/db"
	"contrex/internal/ticket"
)

// Ajustes es el servicio de la sección Ajustes
type Ajustes struct {
	store *db.Store
	ses   *Sesion
}

// AConf son todos los ajustes, como los ve React.
type AConf struct {
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"`
	Telefono  string `json:"telefono"`
	RFC       string `json:"rfc"`
	Mensaje   string `json:"mensaje"`
	Impresora string `json:"impresora"`
	Ancho     int    `json:"ancho"`
	Auto      bool   `json:"auto"`
}

// AResp es un archivo de respaldo
type AResp struct {
	Nombre string `json:"nombre"`
	Fecha  string `json:"fecha"`
	Tam    int64  `json:"tam"`
}

var (
	ErrSinImpresora = errors.New("elige una impresora primero")
	ErrSinLp        = errors.New("no se encontró el comando lp: instala CUPS para poder imprimir")
	rfcOK           = regexp.MustCompile(`^[A-ZÑ&]{3,4}\d{6}[A-Z0-9]{3}$`)
)

// ---- Leer y guardar ----

// Ver regresa los ajustes actuales
func (a *Ajustes) Ver() (AConf, error) {
	if !a.ses.admin() {
		return AConf{}, ErrPermiso
	}
	return leerConf(a.store)
}

// Guardar valida y guarda los ajustes
func (a *Ajustes) Guardar(c AConf) (AConf, error) {
	if !a.ses.admin() {
		return AConf{}, ErrPermiso
	}
	c = limpiar(c)
	if c.Nombre == "" {
		return c, errors.New("el nombre del negocio es obligatorio")
	}
	if c.RFC != "" && !rfcOK.MatchString(c.RFC) {
		return c, errors.New("el RFC no es válido (12 o 13 caracteres, ej. COJA900101AB1)")
	}
	if c.Auto && c.Impresora == "" {
		return c, errors.New("para imprimir al cobrar, primero elige una impresora")
	}
	err := a.store.GuardarAjustes(map[string]string{
		"nombre": c.Nombre, "direccion": c.Direccion, "telefono": c.Telefono,
		"rfc": c.RFC, "mensaje": c.Mensaje, "impresora": c.Impresora,
		"ancho": strconv.Itoa(c.Ancho), "auto": strconv.FormatBool(c.Auto),
	})
	return c, err
}

// leerConf no pide admin: la usa también la Caja para imprimir
func leerConf(store *db.Store) (AConf, error) {
	m, err := store.Ajustes()
	if err != nil {
		return AConf{}, err
	}
	c := AConf{
		Nombre: m["nombre"], Direccion: m["direccion"], Telefono: m["telefono"],
		RFC: m["rfc"], Mensaje: m["mensaje"], Impresora: m["impresora"], Auto: m["auto"] == "true",
	}
	c.Ancho, _ = strconv.Atoi(m["ancho"])
	if len(m) == 0 {
		c.Mensaje = "¡Gracias por su compra!"
	}
	return limpiar(c), nil
}

// limpiar quita espacios y deja valores válidos
func limpiar(c AConf) AConf {
	t := strings.TrimSpace
	c.Nombre, c.Direccion, c.Telefono, c.Mensaje, c.Impresora = t(c.Nombre), t(c.Direccion), t(c.Telefono), t(c.Mensaje), t(c.Impresora)
	c.RFC = strings.ToUpper(t(c.RFC))
	if c.Ancho != ticket.Ancho80 {
		c.Ancho = ticket.Ancho58
	}
	return c
}

func negocio(c AConf) ticket.Negocio {
	nom := c.Nombre
	if nom == "" {
		nom = "Mi negocio"
	}
	return ticket.Negocio{Nombre: nom, Direccion: c.Direccion, Telefono: c.Telefono, RFC: c.RFC, Mensaje: c.Mensaje}
}

// ---- Ticket ----

// quien es el nombre del usuario que tiene la sesión abierta
func (a *Ajustes) quien() string {
	if u := a.ses.Actual(); u != nil {
		return u.Nombre
	}
	return ""
}

// ejemplo es una venta inventada para la vista previa y la prueba
func ejemplo(cajero string) ticket.Venta {
	return ticket.Venta{
		Folio: 1234, Fecha: time.Now().Format("02/01/2006 15:04"), Cajero: cajero, Metodo: "efectivo",
		Total: 11200, Pagado: 20000, Cambio: 8800,
		Lineas: []ticket.Linea{
			{Nombre: "Coca-Cola 600ml", Cant: 2, Precio: 2200, Subtotal: 4400},
			{Nombre: "Sabritas Original 45g", Cant: 1, Precio: 1800, Subtotal: 1800},
			{Nombre: "Pan Blanco Grande", Cant: 1, Precio: 5000, Subtotal: 5000},
		},
	}
}

// Vista arma el ticket de ejemplo con los datos que se están escribiendo
func (a *Ajustes) Vista(c AConf) (string, error) {
	if !a.ses.admin() {
		return "", ErrPermiso
	}
	c = limpiar(c)
	return ticket.Texto(negocio(c), ejemplo(a.quien()), c.Ancho), nil
}

// Prueba imprime el ticket de ejemplo en la impresora elegida
func (a *Ajustes) Prueba(c AConf) error {
	if !a.ses.admin() {
		return ErrPermiso
	}
	c = limpiar(c)
	if c.Impresora == "" {
		return ErrSinImpresora
	}
	return imprimir(c.Impresora, ticket.Texto(negocio(c), ejemplo(a.quien()), c.Ancho))
}

// Impresoras regresa las impresoras instaladas en el sistema (CUPS)
// Si no hay CUPS, regresa la lista vacía sin error
func (a *Ajustes) Impresoras() ([]string, error) {
	if !a.ses.admin() {
		return nil, ErrPermiso
	}
	out, err := exec.Command("lpstat", "-e").Output()
	if err != nil {
		out, err = exec.Command("lpstat", "-a").Output()
		if err != nil {
			return []string{}, nil
		}
	}
	lista := []string{}
	for _, r := range strings.Split(string(out), "\n") {
		if f := strings.Fields(r); len(f) > 0 {
			lista = append(lista, f[0])
		}
	}
	sort.Strings(lista)
	return lista, nil
}

// imprimir manda el texto a la impresora con "lp" (CUPS, Linux y Mac)
func imprimir(impresora, texto string) error {
	if runtime.GOOS == "windows" {
		return errors.New("imprimir todavía no funciona en Windows")
	}
	if _, err := exec.LookPath("lp"); err != nil {
		return ErrSinLp
	}
	cmd := exec.Command("lp", "-d", impresora, "-t", "Ticket Contrex")
	cmd.Stdin = strings.NewReader(texto)
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		if m := strings.TrimSpace(errBuf.String()); m != "" {
			return fmt.Errorf("no se pudo imprimir: %s", m)
		}
		return fmt.Errorf("no se pudo imprimir: %w", err)
	}
	return nil
}

// imprimirVenta imprime el ticket de una venta, si está activado, imprimir al cobrar
func imprimirVenta(store *db.Store, id, pagado, cambio int64) {
	c, err := leerConf(store)
	if err != nil || !c.Auto || c.Impresora == "" {
		return
	}
	tk, err := store.TicketPorID(id)
	if err != nil {
		log.Println("ticket:", err)
		return
	}
	ls, err := store.Lineas(id)
	if err != nil {
		log.Println("ticket:", err)
		return
	}
	v := ticket.Venta{Folio: tk.ID, Cajero: tk.Cajero, Metodo: tk.Metodo, Total: tk.Total, Pagado: pagado, Cambio: cambio}
	if f, err := time.Parse("2006-01-02 15:04:05", tk.Fecha); err == nil {
		v.Fecha = f.Format("02/01/2006 15:04")
	}
	for _, l := range ls {
		v.Lineas = append(v.Lineas, ticket.Linea{Nombre: l.Nombre, Cant: l.Cant, Precio: l.Precio, Subtotal: l.Subtotal})
	}
	if err := imprimir(c.Impresora, ticket.Texto(negocio(c), v, c.Ancho)); err != nil {
		log.Println("ticket:", err)
	}
}

// ---- Respaldos ----

func dirRespaldos() (string, error) {
	base, err := carpeta()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "Respaldos")
	return dir, os.MkdirAll(dir, 0o755)
}

// Respaldar copia la base completa a un archivo nuevo con la fecha y hora
func (a *Ajustes) Respaldar() (AResp, error) {
	if !a.ses.admin() {
		return AResp{}, ErrPermiso
	}
	dir, err := dirRespaldos()
	if err != nil {
		return AResp{}, err
	}
	nom := "contrex_" + time.Now().Format("2006-01-02_15-04-05") + ".db"
	ruta := filepath.Join(dir, nom)
	if err := a.store.Respaldar(ruta); err != nil {
		return AResp{}, fmt.Errorf("no se pudo hacer el respaldo: %w", err)
	}
	info, err := os.Stat(ruta)
	if err != nil {
		return AResp{}, err
	}
	return AResp{Nombre: nom, Fecha: info.ModTime().Format("02/01/2006 15:04"), Tam: info.Size()}, nil
}

// Respaldos regresa los respaldos hechos, del mas nuevo al mas viejo
func (a *Ajustes) Respaldos() ([]AResp, error) {
	if !a.ses.admin() {
		return nil, ErrPermiso
	}
	dir, err := dirRespaldos()
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := []AResp{}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".db") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, AResp{Nombre: e.Name(), Fecha: info.ModTime().Format("02/01/2006 15:04"), Tam: info.Size()})
	}
	// Los nombres llevan la fecha, así que ordenar el nombre ordena por fecha.
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre > out[j].Nombre })
	return out, nil
}

// AbrirRespaldos abre la carpeta de respaldos en el explorador de archivos
func (a *Ajustes) AbrirRespaldos() error {
	if !a.ses.admin() {
		return ErrPermiso
	}
	dir, err := dirRespaldos()
	if err != nil {
		return err
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	return cmd.Start()
}
