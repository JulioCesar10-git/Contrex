--- Esquema de la base de datos del punto de venta ---

CREATE TABLE IF NOT EXISTS usuarios (
    id            INTEGER PRIMARY  KEY AUTOINCREMENT,
    nombre        TEXT    NOT NULL,
    usuario       TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    rol           TEXT    NOT NULL CHECK (rol IN ('admin', 'cajero')),
    activo        INTEGER NOT NULL DEFAULT 1,
    foto          TEXT    NOT NULL DEFAULT '', -- Data URL --
    telefono      TEXT    NOT NULL DEFAULT '',
    correo        TEXT    NOT NULL DEFAULT '',
    creado_en     TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS productos (
    id              INTEGER PRIMARY  KEY AUTOINCREMENT,
    codigo_barras   TEXT    NOT NULL UNIQUE,
    nombre          TEXT    NOT NULL,
    precio_centavos INTEGER NOT NULL CHECK (precio_centavos >= 0),
    costo_centavos  INTEGER NOT NULL DEFAULT 0 CHECK (costo_centavos >= 0),
    stock           INTEGER NOT NULL DEFAULT 0,
    stock_minimo    INTEGER NOT NULL DEFAULT 0,
    activo          INTEGER NOT NULL DEFAULT 1,
    categoria       TEXT    NOT NULL DEFAULT '',
    marca           TEXT    NOT NULL DEFAULT '',
    caducidad       TEXT    NOT NULL DEFAULT '',
    imagen          TEXT    NOT NULL DEFAULT '',
    proveedor_id    INTEGER REFERENCES proveedores (id),
    creado_en       TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_productos_nombre ON productos (nombre);

CREATE TABLE IF NOT EXISTS ventas (
    id              INTEGER PRIMARY  KEY AUTOINCREMENT,
    usuario_id      INTEGER NOT NULL REFERENCES usuarios (id),
    total_centavos  INTEGER NOT NULL CHECK (total_centavos >= 0),
    pagado_centavos INTEGER NOT NULL CHECK (pagado_centavos >= 0),
    cambio_centavos INTEGER NOT NULL CHECK (cambio_centavos >= 0),
    metodo_pago     TEXT    NOT NULL CHECK (metodo_pago IN ('efectivo', 'tarjeta')),
    fecha           TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    cancelada       INTEGER NOT NULL DEFAULT 0  
);

CREATE INDEX IF NOT EXISTS idx_ventas_fecha ON ventas (fecha);

CREATE TABLE IF NOT EXISTS detalle_venta (
    id                       INTEGER PRIMARY  KEY AUTOINCREMENT,
    venta_id                 INTEGER NOT NULL REFERENCES ventas (id),
    producto_id              INTEGER NOT NULL REFERENCES productos (id),
    cantidad                 INTEGER NOT NULL CHECK (cantidad > 0),
    precio_unitario_centavos INTEGER NOT NULL,
    subtotal_centavos        INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_detalle_ventas ON detalle_venta (venta_id);

CREATE TABLE IF NOT EXISTS tareas (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    texto     TEXT    NOT     NULL,
    fecha     TEXT    NOT     NULL, -- AAAA-MM-DD --
    hecha     INTEGER NOT     NULL DEFAULT 0,
    creado_en TEXT    NOT     NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS proveedores (
    id        INTEGER PRIMARY  KEY AUTOINCREMENT,
    nombre    TEXT    NOT NULL,
    tipo      TEXT    NOT NULL DEFAULT '',
    telefono  TEXT    NOT NULL DEFAULT '',
    correo    TEXT    NOT NULL DEFAULT '',
    cp        TEXT    NOT NULL DEFAULT '',
    estado    TEXT    NOT NULL DEFAULT '',
    colonia   TEXT    NOT NULL DEFAULT '',
    calle     TEXT    NOT NULL DEFAULT '',
    numero    TEXT    NOT NULL DEFAULT '',
    creado_en TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cortes (
    id         INTEGER PRIMARY  KEY AUTOINCREMENT,
    usuario_id INTEGER NOT NULL REFERENCES usuarios (id),
    fecha      TEXT    NOT NULL,                          
    fondo      INTEGER NOT NULL DEFAULT 0,
    efectivo   INTEGER NOT NULL DEFAULT 0,
    tarjeta    INTEGER NOT NULL DEFAULT 0,
    entradas   INTEGER NOT NULL DEFAULT 0,
    salidas    INTEGER NO  NULL DEFAULT 0,
    tickets    INTEGER NOT NULL DEFAULT 0,
    contado    INTEGER NOT NULL DEFAULT 0,
    diferencia INTEGER NOT NULL DEFAULT 0,                
    notas      TEXT    NOT NULL DEFAULT '',
    hecho_por  INTEGER NOT NULL REFERENCES usuarios (id),
    creado_en  TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (usuario_id, fecha)                          
);

CREATE TABLE IF NOT EXISTS ajustes (
    clave TEXT PRIMARY KEY,
    valor TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS aperturas (
    id         INTEGER PRIMARY  KEY AUTOINCREMENT,
    usuario_id INTEGER NOT NULL REFERENCES usuarios (id),
    fecha      TEXT    NOT NULL,
    hora       TEXT    NOT NULL,
    fondo      INTEGER NOT NULL DEFAULT 0,
    UNIQUE (usuario_id, fecha)
);

CREATE TABLE IF NOT EXISTS movs_caja (
    id         INTEGER PRIMARY  KEY AUTOINCREMENT,
    usuario_id INTEGER NOT NULL REFERENCES usuarios (id),
    fecha      TEXT    NOT NULL,
    tipo       TEXT    NOT NULL CHECK (tipo IN ('entrada', 'salida')),
    monto      INTEGER NOT NULL CHECK (monto > 0),
    motivo     TEXT    NOT NULL 
);

CREATE TABLE IF NOT EXISTS devoluciones (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    venta_id        INTEGER NOT NULL REFERENCES ventas (id),
    usuario_id      INTEGER NOT NULL REFERENCES usuarios (id),
    autorizo        INTEGER NOT NULL REFERENCES usuarios (id),
    fecha           TEXT    NOT NULL,
    metodo          TEXT    NOT NULL,
    total           INTEGER NOT NULL,
    motivo          TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS detalle_devolucion (
    id              INTEGER PRIMARY  KEY AUTOINCREMENT,
    devolucion_id   INTEGER NOT NULL REFERENCES devoluciones (id),
    producto_id     INTEGER NOT NULL REFERENCES productos (id),
    cantidad        INTEGER NOT NULL CHECK (cantidad > 0),
    precio_unitario INTEGER NOT NULL,
    subtotal        INTEGER NOT NULL
);