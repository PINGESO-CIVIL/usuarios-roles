package simulado

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/usuarios-roles/apps/api/internal/store/memoria"
)

// Conjunto reúne las implementaciones simuladas que necesita internal/api
type Conjunto struct {
	Productos    *Productos
	Servicios    *Servicios
	Credenciales *Credenciales
	Catalogo     *Catalogo
	Roles        *RolesProducto
}

// Nuevo arma el conjunto simulado. aceptarCredencialFija habilita CredencialGestorDocumental,
// que está publicada en el repositorio: main.go solo la habilita con API_ENV=dev o test
func Nuevo(aceptarCredencialFija bool) Conjunto {
	return Conjunto{
		Productos: &Productos{}, Servicios: &Servicios{}, Credenciales: &Credenciales{aceptarFija: aceptarCredencialFija},
		Catalogo: &Catalogo{respuestas: map[string]respuestaGuardada{}}, Roles: &RolesProducto{},
	}
}

func noEncontrado(mensaje string) error {
	return service.NuevoErrorNegocio(service.ErrNoEncontrado, mensaje)
}

func conflicto(mensaje string) error {
	return service.NuevoErrorNegocio(service.ErrConflicto, mensaje)
}

func invalido(mensaje string) error {
	return service.NuevoErrorNegocio(service.ErrValidacion, mensaje)
}

// --- Productos ---

// Productos simula el CRUD de productos (M3)
type Productos struct{}

// Listar devuelve los productos de ejemplo
func (Productos) Listar(context.Context) ([]service.Producto, error) {
	return productos(), nil
}

// Obtener busca un producto por código
func (Productos) Obtener(_ context.Context, codigo string) (service.Producto, error) {
	return buscarProducto(codigo)
}

func buscarProducto(codigo string) (service.Producto, error) {
	for _, p := range productos() {
		if p.Codigo == codigo {
			return p, nil
		}
	}
	return service.Producto{}, noEncontrado("El producto " + codigo + " no existe")
}

// Crear devuelve el producto pedido, como si se hubiera guardado
func (Productos) Crear(_ context.Context, n service.NuevoProducto) (service.Producto, error) {
	if _, err := buscarProducto(n.Codigo); err == nil {
		return service.Producto{}, conflicto("Ya existe un producto con el código " + n.Codigo)
	}
	resumen, err := resumirServicios(n.Servicios)
	if err != nil {
		return service.Producto{}, err
	}
	return service.Producto{
		Codigo: n.Codigo, Nombre: n.Nombre, Descripcion: n.Descripcion, Servicios: resumen,
		CreadoEn: momento, ActualizadoEn: momento,
	}, nil
}

// Actualizar aplica los cambios sobre el producto de ejemplo
func (Productos) Actualizar(_ context.Context, codigo string, c service.CambiosProducto) (service.Producto, error) {
	p, err := buscarProducto(codigo)
	if err != nil {
		return p, err
	}
	if codigo == service.ProductoPorDefecto {
		return service.Producto{}, conflicto("El producto por_defecto no se modifica")
	}
	if c.Nombre != nil {
		p.Nombre = *c.Nombre
	}
	if c.Descripcion != nil {
		p.Descripcion = *c.Descripcion
	}
	return p, nil
}

// Eliminar rechaza por_defecto y los productos con roles; todos los de ejemplo tienen roles
func (Productos) Eliminar(_ context.Context, codigo string) error {
	if _, err := buscarProducto(codigo); err != nil {
		return err
	}
	if codigo == service.ProductoPorDefecto {
		return conflicto("El producto por_defecto no se elimina")
	}
	return conflicto("El producto tiene roles: elimínalos antes")
}

// Servicios devuelve los servicios que usa un producto
func (Productos) Servicios(_ context.Context, codigo string) ([]service.ServicioResumen, error) {
	p, err := buscarProducto(codigo)
	return p.Servicios, err
}

// AsignarServicios reemplaza los servicios de un producto (P7: no se quita un servicio en uso)
func (Productos) AsignarServicios(_ context.Context, codigo string, servicios []string) ([]service.ServicioResumen, error) {
	p, err := buscarProducto(codigo)
	if err != nil {
		return nil, err
	}
	if codigo == service.ProductoPorDefecto {
		return nil, conflicto("El producto por_defecto usa todos los servicios")
	}
	resumen, err := resumirServicios(servicios)
	if err != nil {
		return nil, err
	}
	for _, actual := range p.Servicios {
		if !slices.Contains(servicios, actual.Codigo) && servicioEnUso(codigo, actual.Codigo) {
			return nil, conflicto("Los roles del producto usan permisos de " + actual.Codigo + ": quítalos antes")
		}
	}
	return resumen, nil
}

// servicioEnUso indica si algún rol del producto tiene un permiso del servicio
func servicioEnUso(producto, servicio string) bool {
	for _, r := range rolesDe(producto) {
		for _, permiso := range r.Permisos {
			if dueno, ok := duenoDe(permiso); ok && dueno == servicio {
				return true
			}
		}
	}
	return false
}

func resumirServicios(codigos []string) ([]service.ServicioResumen, error) {
	resultado := []service.ServicioResumen{}
	for _, codigo := range codigos {
		s, err := buscarServicio(codigo)
		if err != nil {
			return nil, invalido("El servicio " + codigo + " no existe")
		}
		resultado = append(resultado, service.ServicioResumen{Codigo: s.Codigo, Nombre: s.Nombre})
	}
	return resultado, nil
}

// --- Servicios y credenciales ---

// Servicios simula el registro de servicios y la emisión de credenciales (M2)
type Servicios struct{}

// Listar devuelve los servicios de ejemplo
func (Servicios) Listar(context.Context) ([]service.ServicioRegistrado, error) {
	return servicios(), nil
}

// Obtener busca un servicio por código
func (Servicios) Obtener(_ context.Context, codigo string) (service.ServicioRegistrado, error) {
	return buscarServicio(codigo)
}

func buscarServicio(codigo string) (service.ServicioRegistrado, error) {
	for _, s := range servicios() {
		if s.Codigo == codigo {
			return s, nil
		}
	}
	return service.ServicioRegistrado{}, noEncontrado("El servicio " + codigo + " no existe")
}

// Crear devuelve el servicio pedido, sin catálogo todavía
func (Servicios) Crear(_ context.Context, n service.NuevoServicio) (service.ServicioRegistrado, error) {
	if _, err := buscarServicio(n.Codigo); err == nil {
		return service.ServicioRegistrado{}, conflicto("Ya existe un servicio con el código " + n.Codigo)
	}
	return service.ServicioRegistrado{Codigo: n.Codigo, Nombre: n.Nombre, Descripcion: n.Descripcion, CreadoEn: momento}, nil
}

// Credenciales lista las credenciales de un servicio, sin secretos
func (Servicios) Credenciales(_ context.Context, servicio string) ([]service.Credencial, error) {
	if _, err := buscarServicio(servicio); err != nil {
		return nil, err
	}
	if servicio != ServicioGestorDocumental {
		return []service.Credencial{}, nil
	}
	return []service.Credencial{credencialEjemplo()}, nil
}

func credencialEjemplo() service.Credencial {
	uso := momento
	return service.Credencial{
		ID: IDCredencialGestorDocumental, Servicio: ServicioGestorDocumental,
		Descripcion: "CI del Gestor Documental", CreadaEn: momento, UltimoUso: &uso,
	}
}

// EmitirCredencial crea una credencial con un secreto al azar. El simulador no la recuerda:
// para probar el PUT del catálogo usa CredencialGestorDocumental
func (Servicios) EmitirCredencial(_ context.Context, servicio, descripcion string) (service.CredencialEmitida, error) {
	if _, err := buscarServicio(servicio); err != nil {
		return service.CredencialEmitida{}, err
	}
	id := uuid.New()
	secreto := make([]byte, 32)
	_, _ = rand.Read(secreto)
	return service.CredencialEmitida{
		Credencial: service.Credencial{ID: id, Servicio: servicio, Descripcion: descripcion, CreadaEn: momento},
		Secreto:    "srv_" + strings.ReplaceAll(id.String(), "-", "") + "_" + base64.RawURLEncoding.EncodeToString(secreto),
	}, nil
}

// RevocarCredencial acepta revocar cualquier credencial de un servicio existente (repetirlo no falla)
func (Servicios) RevocarCredencial(_ context.Context, servicio string, id uuid.UUID) error {
	if _, err := buscarServicio(servicio); err != nil {
		return err
	}
	if servicio != ServicioGestorDocumental || id != IDCredencialGestorDocumental {
		return noEncontrado("La credencial no existe")
	}
	return nil
}

// Credenciales autentica las credenciales de servicio (M2 la reemplaza por el hash guardado)
// El valor cero rechaza todo: la credencial fija solo vale si se habilita al armarlo
type Credenciales struct {
	aceptarFija bool
}

var hashCredencialGestor = sha256.Sum256([]byte(CredencialGestorDocumental))

// AutenticarServicio devuelve el servicio dueño de la credencial
func (c Credenciales) AutenticarServicio(_ context.Context, credencial string) (string, error) {
	hash := sha256.Sum256([]byte(credencial))
	if c.aceptarFija && subtle.ConstantTimeCompare(hash[:], hashCredencialGestor[:]) == 1 {
		return ServicioGestorDocumental, nil
	}
	return "", service.NuevoErrorNegocio(service.ErrNoAutenticado, "La credencial de servicio no es válida o está revocada")
}

// --- Catálogo ---

// Catalogo simula el registro y la consulta del catálogo de permisos (M2)
// Solo recuerda las respuestas por Idempotency-Key, para mostrar el comportamiento acordado
type Catalogo struct {
	mu         sync.Mutex
	respuestas map[string]respuestaGuardada
}

type respuestaGuardada struct {
	huella    string
	resultado service.ResultadoCatalogo
}

// Registrar compara el catálogo enviado con el de ejemplo y devuelve lo que cambiaría
func (c *Catalogo) Registrar(_ context.Context, r service.RegistroCatalogo) (service.ResultadoCatalogo, error) {
	huella := huellaDe(r.Permisos)
	clave := r.Servicio + "\x00" + r.IdempotencyKey
	if r.IdempotencyKey != "" {
		c.mu.Lock()
		guardada, ok := c.respuestas[clave]
		c.mu.Unlock()
		if ok {
			if guardada.huella != huella {
				return service.ResultadoCatalogo{}, invalido("La Idempotency-Key ya se usó con otro catálogo")
			}
			return guardada.resultado, nil
		}
	}

	resultado, err := compararCatalogo(r)
	if err != nil {
		return resultado, err
	}
	if r.IdempotencyKey != "" {
		c.mu.Lock()
		c.respuestas[clave] = respuestaGuardada{huella: huella, resultado: resultado}
		c.mu.Unlock()
	}
	return resultado, nil
}

func huellaDe(permisos []service.PermisoDeclarado) string {
	crudo, _ := json.Marshal(permisos)
	suma := sha256.Sum256(crudo)
	return hex.EncodeToString(suma[:])
}

func compararCatalogo(r service.RegistroCatalogo) (service.ResultadoCatalogo, error) {
	anterior := map[string]service.PermisoCatalogo{}
	for _, p := range catalogos()[r.Servicio].Permisos {
		anterior[p.Codigo] = p
	}
	resultado := service.ResultadoCatalogo{
		Servicio: r.Servicio, Permisos: []service.PermisoCatalogo{},
		Agregados: []string{}, Actualizados: []string{}, Retirados: []string{}, Reactivados: []string{},
	}
	declarados := map[string]bool{}
	for _, p := range r.Permisos {
		if declarados[p.Codigo] {
			return service.ResultadoCatalogo{}, invalido("El permiso " + p.Codigo + " está repetido")
		}
		declarados[p.Codigo] = true
		if dueno, ok := duenoDe(p.Codigo); ok && dueno != r.Servicio {
			return service.ResultadoCatalogo{}, conflicto("El permiso " + p.Codigo + " pertenece al servicio " + dueno)
		}
		previo, existia := anterior[p.Codigo]
		switch {
		case !existia:
			resultado.Agregados = append(resultado.Agregados, p.Codigo)
		case previo.Estado == service.PermisoRetirado:
			resultado.Reactivados = append(resultado.Reactivados, p.Codigo)
		case previo.Descripcion != p.Descripcion || !slices.Equal(previo.Endpoints, p.Endpoints):
			resultado.Actualizados = append(resultado.Actualizados, p.Codigo)
		}
		resultado.Permisos = append(resultado.Permisos, service.PermisoCatalogo{
			Codigo: p.Codigo, Descripcion: p.Descripcion, Endpoints: p.Endpoints, Estado: service.PermisoActivo,
		})
	}
	for codigo, previo := range anterior {
		if declarados[codigo] {
			continue
		}
		if previo.Estado == service.PermisoActivo {
			resultado.Retirados = append(resultado.Retirados, codigo)
			retirado := momento
			previo.Estado, previo.RetiradoEn = service.PermisoRetirado, &retirado
		}
		resultado.Permisos = append(resultado.Permisos, previo)
	}
	slices.SortFunc(resultado.Permisos, func(a, b service.PermisoCatalogo) int { return strings.Compare(a.Codigo, b.Codigo) })
	slices.Sort(resultado.Retirados)
	return resultado, nil
}

// duenoDe devuelve el servicio que registró un permiso (E5)
func duenoDe(permiso string) (string, bool) {
	for servicio, c := range catalogos() {
		for _, p := range c.Permisos {
			if p.Codigo == permiso {
				return servicio, true
			}
		}
	}
	return "", false
}

// Listar devuelve los catálogos de todos los servicios o, con producto, los de sus servicios
func (*Catalogo) Listar(_ context.Context, producto string) ([]service.CatalogoServicio, error) {
	codigos := []string{}
	if producto == "" {
		for _, s := range todosServicios {
			codigos = append(codigos, s.Codigo)
		}
	} else {
		p, err := buscarProducto(producto)
		if err != nil {
			return nil, err
		}
		for _, s := range p.Servicios {
			codigos = append(codigos, s.Codigo)
		}
	}
	resultado := []service.CatalogoServicio{}
	for _, codigo := range codigos {
		resultado = append(resultado, catalogos()[codigo])
	}
	return resultado, nil
}

// Obtener devuelve el catálogo de un servicio
func (*Catalogo) Obtener(_ context.Context, servicio string) (service.CatalogoServicio, error) {
	c, ok := catalogos()[servicio]
	if !ok {
		return c, noEncontrado("El servicio " + servicio + " no existe")
	}
	return c, nil
}

// --- Roles y asignación por producto ---

// RolesProducto simula los roles y la asignación por producto (M3). No aplica el alcance
// del token (E7): eso llega con el claim producto en M4
type RolesProducto struct{}

func rolesProducto(producto string) ([]service.Rol, error) {
	if _, err := buscarProducto(producto); err != nil {
		return nil, err
	}
	return rolesDe(producto), nil
}

func buscarRol(producto string, id uuid.UUID) (service.Rol, error) {
	roles, err := rolesProducto(producto)
	if err != nil {
		return service.Rol{}, err
	}
	for _, r := range roles {
		if r.ID == id {
			return r, nil
		}
	}
	return service.Rol{}, noEncontrado("El rol no existe en el producto " + producto)
}

// Listar devuelve los roles de un producto
func (RolesProducto) Listar(_ context.Context, producto string) ([]service.Rol, error) {
	return rolesProducto(producto)
}

// Obtener devuelve un rol del producto
func (RolesProducto) Obtener(_ context.Context, producto string, id uuid.UUID) (service.Rol, error) {
	return buscarRol(producto, id)
}

// Crear valida el rol contra el catálogo (E9) y lo devuelve como si se hubiera guardado
func (RolesProducto) Crear(_ context.Context, producto string, n service.NuevoRol) (service.Rol, error) {
	roles, err := rolesProducto(producto)
	if err != nil {
		return service.Rol{}, err
	}
	for _, r := range roles {
		if r.Nombre == n.Nombre {
			return service.Rol{}, conflicto("Ya existe un rol con ese nombre en el producto")
		}
	}
	if err := validarPermisos(producto, n.Permisos); err != nil {
		return service.Rol{}, err
	}
	return service.Rol{
		ID: uuid.New(), Nombre: n.Nombre, Descripcion: n.Descripcion, Permisos: ordenados(n.Permisos),
		CreadoEn: momento, ActualizadoEn: momento,
	}, nil
}

// Actualizar aplica los cambios sobre el rol de ejemplo
func (RolesProducto) Actualizar(_ context.Context, producto string, id uuid.UUID, c service.CambiosRol) (service.Rol, error) {
	r, err := buscarRol(producto, id)
	if err != nil {
		return r, err
	}
	if esAdministrador(producto, r) {
		return service.Rol{}, conflicto("El rol administrador está protegido")
	}
	if c.Descripcion != nil {
		r.Descripcion = *c.Descripcion
	}
	if c.Permisos != nil {
		nuevos := []string{}
		for _, p := range *c.Permisos {
			if !slices.Contains(r.Permisos, p) {
				nuevos = append(nuevos, p)
			}
		}
		if err := validarPermisos(producto, nuevos); err != nil {
			return service.Rol{}, err
		}
		r.Permisos = ordenados(*c.Permisos)
	}
	return r, nil
}

// Eliminar rechaza el administrador y los roles asignados
func (RolesProducto) Eliminar(_ context.Context, producto string, id uuid.UUID) error {
	r, err := buscarRol(producto, id)
	if err != nil {
		return err
	}
	if esAdministrador(producto, r) {
		return conflicto("El rol administrador está protegido")
	}
	for _, ids := range asignaciones[producto] {
		if slices.Contains(ids, id) {
			return conflicto("El rol está asignado a usuarios")
		}
	}
	return nil
}

// RolesDeUsuario devuelve los roles de un usuario del seed en el producto
func (RolesProducto) RolesDeUsuario(_ context.Context, producto string, usuario uuid.UUID) ([]service.RolResumen, error) {
	if _, err := buscarProducto(producto); err != nil {
		return nil, err
	}
	if _, ok := asignaciones[service.ProductoPorDefecto][usuario]; !ok {
		return nil, noEncontrado("El usuario no existe")
	}
	return resumenes(producto, asignaciones[producto][usuario])
}

// AsignarRoles reemplaza los roles del usuario en el producto y los devuelve
func (RolesProducto) AsignarRoles(_ context.Context, producto string, usuario uuid.UUID, rolIDs []uuid.UUID) ([]service.RolResumen, error) {
	if _, err := buscarProducto(producto); err != nil {
		return nil, err
	}
	if _, ok := asignaciones[service.ProductoPorDefecto][usuario]; !ok {
		return nil, noEncontrado("El usuario no existe")
	}
	if producto == service.ProductoPorDefecto && usuario == memoria.IDUsuarioAdmin &&
		!slices.Contains(rolIDs, memoria.IDRolAdministrador) {
		return nil, conflicto("Debe quedar al menos un administrador activo")
	}
	return resumenes(producto, rolIDs)
}

func resumenes(producto string, ids []uuid.UUID) ([]service.RolResumen, error) {
	resultado := []service.RolResumen{}
	for _, id := range ids {
		r, err := buscarRol(producto, id)
		if err != nil {
			return nil, invalido("El rol " + id.String() + " no es del producto " + producto)
		}
		resultado = append(resultado, service.RolResumen{ID: r.ID, Nombre: r.Nombre})
	}
	return resultado, nil
}

// validarPermisos aplica E9: fuera de por_defecto, cada permiso tiene que estar activo en el
// catálogo de un servicio del producto
func validarPermisos(producto string, permisos []string) error {
	if producto == service.ProductoPorDefecto {
		return nil
	}
	p, err := buscarProducto(producto)
	if err != nil {
		return err
	}
	for _, permiso := range permisos {
		dueno, ok := duenoDe(permiso)
		if !ok {
			return invalido("El permiso " + permiso + " no está en el catálogo")
		}
		if !slices.ContainsFunc(p.Servicios, func(s service.ServicioResumen) bool { return s.Codigo == dueno }) {
			return invalido("El permiso " + permiso + " es del servicio " + dueno + ", que el producto no usa")
		}
		if estaRetirado(dueno, permiso) {
			return invalido("El permiso " + permiso + " está retirado del catálogo")
		}
	}
	return nil
}

func estaRetirado(servicio, permiso string) bool {
	for _, p := range catalogos()[servicio].Permisos {
		if p.Codigo == permiso {
			return p.Estado == service.PermisoRetirado
		}
	}
	return false
}

func esAdministrador(producto string, r service.Rol) bool {
	return producto == service.ProductoPorDefecto && r.Nombre == service.RolAdministrador
}

func ordenados(permisos []string) []string {
	resultado := slices.Clone(permisos)
	slices.Sort(resultado)
	return slices.Compact(resultado)
}
