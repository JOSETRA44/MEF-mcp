# Fuentes del MEF: endpoints y comportamiento observado

Ninguna de estas fuentes tiene API oficial documentada. Consulta Amigable y Datos Abiertos se re-verificaron en vivo el **2026-12-25** (la primera verificación fue el 2026-09-10). Invierte.pe **no se pudo re-verificar** ese día: ver su sección. Si algo cambia, captura un fixture nuevo y actualiza esta página.

## Consulta Amigable: ejecución del gasto (`amigable`)

**Endpoint:** `GET https://apps5.mineco.gob.pe/transparencia/Navegador/Navegar_7.aspx`

Parece una app ASP.NET WebForms con estado (ViewState, postbacks), pero su URL de exportación es **stateless**:

```
?_uhc=yes&0=&1=E&2=01&3=&y=2026&ap=ActProy&cpage=1&psize=1000
```

- **Nombre del parámetro:** código de dimensión. **Valor:** la clave seleccionada. **Valor vacío:** la dimensión que se agrupa. **Orden:** la ruta de drill-down. `0=` es la raíz (TOTAL).
- `y` es el año. `ap` es `ActProy` | `Actividad` | `Proyecto`. `cpage` y `psize` paginan, hasta 1000 filas.
- **Años que sirve `Navegar_7`: 2012–hoy.** El selector de la web lista 1999–2026, pero para `y=1999…2011` esta página responde su página de error ("Ha surgido un error al realizar la operación > col8 is neither a DataColumn nor a DataRelation for table ."): esos años viven en otro navegador (`Navegar_4`/`Navegar_3`, con menos columnas, sin certificación) que mef no lee.
- **Un año que no está en su lista se sustituye en silencio por el actual:** `y=1998` y `y=2027` devolvieron los datos de 2026. El año realmente servido está en el script de la página (`ano = "2026";`) y se comprueba en cada respuesta; cada enero, hasta que el MEF abra el año nuevo, pedirlo es un error.
- Funciona sin cookies ni sesión: verificado desde sesión nueva, ~3–4 s por página el 2026-12-25 (~1.1 s en septiembre).

**Mapa de dimensiones** (barrido de los códigos 0–45; el encabezado oficial está en `td#ctl00_CPH1_Mt0_td1`):

| Código | Dimensión | Código | Dimensión |
|---|---|---|---|
| 1 | Nivel de Gobierno (E/R/M) | 22 | Trimestre |
| 2 | Sector | 23 | Mes |
| 3 | Pliego | 24 | Genérica |
| 4 | Unidad Ejecutora | 25 | Sub-Genérica |
| 5 | Departamento (ejecutora) | 26 | Detalle Sub-Genérica |
| 6 | Provincia | 27 | Específica |
| 7 | Municipalidad | 28 | Detalle Específica |
| 8 | Función | 30 | Categoría Presupuestal |
| 13 | Meta (~45 s) | 31 | Producto/Proyecto |
| 14 | Fuente de Financiamiento | 32 | Actividad/Acción/Obra (~24 s) |
| 15 | Rubro | 33 | División Funcional |
| 17 | Tipo de Recurso | 34 | Grupo Funcional (~10 s) |
| 21 | Departamento (meta) | 35 | Finalidad (~25 s) |
| 36 | Mancomunidad | 37 / 38 | Gob. Locales / Regionales – Mancomunidades |

- 9–12, 16 y 29 no devuelven filas.
- 18–20 (Genérica de Gasto, Modalidad, Elemento) son del clasificador antiguo y están vacíos en 2026.
- 0 y 39–45 solo devuelven la fila TOTAL.
- Latencias medidas en serie, sin filtros, el 2026-12-25.

**Códigos que solo son únicos bajo su padre** (agrupando cada dimensión para todo el país en 2026):

- **Pliego** se repite entre sectores: 26 códigos, entre ellos `010` (M. DE EDUCACION y DIRECCION NACIONAL DE INTELIGENCIA) y `011` (M. DE SALUD y DESPACHO PRESIDENCIAL). `3=011` sin sector suma ambos: PIM 11 901 795 845, frente a 11 859 549 475 de `2=11&3=011`. Muchas mancomunidades comparten código con pliegos nacionales.
- **Provincia** se repite en cada departamento (`01`, `02`… de 13 códigos repetidos).
- **Tipo de recurso** se repite entre rubros (`A`, `B`, `C`… 38 códigos repetidos en 130 filas).
- Sector, ejecutora, municipalidad, departamento, función, categoría, fuente, rubro, genérica, específica, división y grupo funcional no repiten códigos.

mef rechaza un filtro de pliego, provincia o tipo de recurso que mezcla entidades (lo detecta agrupando el padre bajo la ruta completa) y `mef_entidades` devuelve el filtro con el padre delante (`sector=11,pliego=011`).

**Otras rarezas de dimensiones:**

- **Mancomunidad (36)** sin filtro devuelve las 2 888 unidades ejecutoras del país; solo tras `37=N` (gobierno-local = mancomunidades) lista las 31 mancomunidades municipales.
- **Municipalidad (7)** sin filtro también lista todas las ejecutoras (2 888 filas, los mismos códigos SEC_EJEC que la dimensión 4).
- **Tipo de recurso (17)**: 126 de 130 filas traen PIA, PIM, certificación y compromiso anual en 0 junto a devengado real (p. ej. `A/0/0/0/788536715.23/788536715.23/520609588.16/0`, BONOS SOBERANOS DEUDA EXTERNA). El avance se reporta `null`, no 0 %.

**Rarezas:**

- **Montos exactos en el radio:** `<input name="grp1" value="COD/PIA/PIM/COMPROMISO_ANUAL/COMPROMISO_MENSUAL/DEVENGADO/GIRADO/CERTIFICACION">`. Las celdas visibles están redondeadas.
- **Filas alternas** con `<tr class="alt" id="trN">`: el `id` no es el primer atributo.
- **Codificación mixta:** declara `charset=utf-8`, pero mezcla bytes Windows-1252 de la base de datos (`Funci\xf3n`) con UTF-8 real del marcado. Se decodifica byte a byte (`textenc.DecodeMixed`).
- **Dimensiones de tiempo sin presupuesto:** mes y trimestre traen PIA y PIM **vacíos** (`1///127861…`), porque el presupuesto es anual. Se reportan como `null`, no como 0, y el avance también es `null`.
- **Nombres de mes con apóstrofo** inicial (`'Enero`), un artefacto de Excel.
- **Fecha de actualización** en `span#ctl00_CPH1_LblLastUpdate` ("23 de diciembre de 2026." el 2026-12-25). Se actualiza a diario en días hábiles.
- **Página de error amable:** ante combinaciones que fallan, el navegador responde HTTP 200 con "Ha surgido un error al realizar la operación > …". Se reporta como error `api` con ese mensaje.
- Con `_tgt=xls` la misma URL devuelve un "Excel" que en realidad es HTML en Windows-1252. No se usa.

**Nombres de entidades (base de `mef_entidades`):** las listas de dimensiones son también el directorio de entidades, y **el MEF abrevia sin criterio dentro de la misma página**:

```
009 | M. DE ECONOMIA Y FINANZAS          036 | MINISTERIO DE TRANSPORTES Y COMUNICACIONES
011 | M. DE SALUD                        040 | MINISTERIO DE DESARROLLO E INCLUSION SOCIAL
010 | M. DE EDUCACION                    037 | MINISTERIO DE VIVIENDA, CONSTRUCCION Y SANEAMIENTO
```

Por eso la búsqueda por nombre no puede exigir la palabra completa: `ministerio` se busca también como `m.`, y los conectores (`de`, `del`, `la`) se ignoran porque el MEF los incluye u omite a voluntad (`GOBIERNO REGIONAL DEL DEPARTAMENTO DE PUNO`). Las municipalidades sí usan el nombre completo (`MUNICIPALIDAD PROVINCIAL DE AREQUIPA`), pero conviven con mancomunidades que contienen el mismo topónimo.

**Verificación (2026-12-25, corte 2026-12-23):** la fila TOTAL del navegador (`0=`) da `/257561619143/305591512374/283745068989.62/278267875805.85/270167218058.84/263275816475.82/293112378013.57`. La suma de E + M + R por nivel coincide al céntimo: PIA 257 561 619 143, PIM 305 591 512 374, devengado 270 167 218 058.84, avance 88.4 %. El orden de los campos del radio (PIA, PIM, compromiso anual, compromiso mensual, devengado, girado, certificación) se contrastó con las celdas visibles de la fila E. M. DE SALUD (`sector=11,pliego=011`): PIM 11 859 549 475, devengado 11 226 996 186.57, avance 94.7 %.

(Verificación anterior, 2026-09-10, corte 2026-09-09: PIM 287 487 003 991, avance 62.2 %.)

## Datos Abiertos (`datosabiertos`)

**Catálogo** (SPA Angular; rutas tomadas de su bundle JS):

- `POST https://datosabiertos.mef.gob.pe/Rest/PortalWebDatasets/v1.0/getDatasets` con `{"search","sort":null,"tags":[],"formats":[],"categories":[slug],"page"}`. Devuelve 10 por página, `countTotal`, `pagesCount`. **Filtra el SQL generado** en el campo `debug`.
- `POST …/Rest/PortalWebDatasetDetalle/v1.0/getDatasetDetalle` con `{"dataset": slug}`. Devuelve categoría, metadatos, `resources[]` (`resource_id`, `resource_url`, `resource_download_url_zip`).
- **75 datasets, 1 028 recursos, 6 categorías** (2026-12-25): `presupuesto-publico` (35), `contabilidad-publica` (11), `inversion-publica` (9), `recursos-humanos-del-sector-publico` (8), `endeudamiento-y-tesoro-publico` (7), `abastecimiento-del-sector-publico` (5). El más reciente, `ejecucin-de-gastos-orientados-a-la-atencin-de-personas-con-discapacidad`, se creó el 2026-11-27 (el 2026-09-10 había 74 y 1 024).
- Un slug inexistente devuelve `{"oCod":"200","status":"9001"}` sin dataset: se reporta `not_found`.
- UTF-8 correcto.
- El antiguo `datosabiertos.gob.pe` (CKAN) y `/api/3/action/*` ya no existen; `/api/3/action/status_show` devuelve la SPA (re-verificado el 2026-12-25).

**Datastore:** `GET https://api.datosabiertos.mef.gob.pe/DatosAbiertos/v1/datastore_search?resource_id&limit&offset&filters={json}&q`

- Backend PostgreSQL detrás de un wrapper Perl (`../WebService/DatosAbiertos/v1/*.pm`).
- **Éxito:** `{"help","sucess":"true","next","result":{…},"records":[…]}`. Ojo: `sucess` va con una sola "c". Los valores son texto (o `null`) y las **claves salen en orden de hash**, que cambia entre respuestas.
- `result.include_total` trae el **total de filas que cumplen los filtros**, no solo las de la página: 7 810 490 sin filtro en `comparativo_gastos_2012_2016`, 1 836 786 con `NIVEL_GOBIERNO=R`, 349 690 con `q=AREQUIPA`. mef lo expone como `meta.total_registros`.
- **Error (desde finales de 2026):** HTTP 400 con `{"oCod":"400","oDes":"Recurso o filtros invalidos",…}`, **igual para una columna inexistente que para un `resource_id` inexistente**. Ya no se filtra el SQL. mef distingue la causa con una fila sin filtros: si el recurso responde, es `usage` y el hint lista sus columnas (las claves de esa fila); si no, `not_found`.
- **Error (observado hasta 2026-09):** `{"oCod":"409","oDes":[{"err":"42703","sql":"SELECT \"COL1\",… FROM …"}],"iURI",…}`, con el SQL y todas las columnas válidas; `42P01` era tabla inexistente. mef lo sigue entendiendo por si vuelve.
- Un `offset` más allá del final devuelve `records: null` con `include_total` > 0 (tardó ~68 s): fin de datos, no error.
- `records: null` sin filtros y `include_total: "0"` significa que el recurso no está cargado en el datastore. Pasa con archivos de varios GB, como `comparativo_gastos_2022_2026` (re-verificado el 2026-12-25).
- `filters` es igualdad exacta y distingue mayúsculas. No hay `include_total`.
- **Latencia:** sin filtro, 1–3 s por página pequeña (2–20 s por página de 5000 filas en septiembre). **Con filtro o `q`, ~2 min por página** (128 s medidos el 2026-12-25; ~86 s en septiembre), porque recorre la tabla entera.
- `datastore_search_sql` responde 404 (re-verificado el 2026-12-25).
- `dump?id=…&filters={}` es **asíncrono**: responde texto plano "Creando Consulta" con `Refresh: 2`. No se usa en v1.
- **Archivos:** `https://fs.datosabiertos.mef.gob.pe/datastorefiles/<nombre>.csv|.zip`.

## Invierte.pe: Seguimiento de Inversiones (`invierte`)

**Base:** `https://ofi5.mef.gob.pe/invierteWS`. Todos son `POST` form-urlencoded (endpoints de `/ssi/Scripts/repssi/*.js`).

> **No re-verificado el 2026-12-25.** Ese día `ofi5.mef.gob.pe` no respondió desde dos redes distintas: desde la red de trabajo el túnel TLS se estableció y el servidor cerró sin respuesta (`curl: (52) Empty reply from server`, `unexpected EOF`); desde un runner de GitHub Actions todas las peticiones agotaron 60 s, mientras las otras tres fuentes respondían en 1–2 s desde el mismo runner. No se sabe si es una caída o un bloqueo por origen. Todo lo que sigue es lo observado el **2026-09-10** y no se ha podido contrastar después.

| Endpoint | Parámetros | Devuelve |
|---|---|---|
| `/Ssi/traeDetInvSSI` | `id` (CUI), `tipo=SIAF` \| `SNIP` | Ficha completa (1 registro) |
| `/Dashboard/busInvNombreSSI` | `des_inv` (texto), `tipo=NOM` | ≤ 20 coincidencias, sin montos |
| `/Dashboard/traeDevengSSI` | `id`, `tipo=UEP` \| `ANIO` \| `MES` \| `FTE` \| `ESPECIF` | Ejecución por ejecutora / año / mes / fuente / específica |
| `/Ssi/traeContratoSeaceDWH` | `id`, `codsnip`, `vers=v2` | Contratos SEACE |
| `/Ssi/traeDatosObraCGR` | `id` | Obras InfoObras (Contraloría) |

**Rarezas:**

- **CUI inexistente:** devuelve `[]`, no 404.
- **Parámetro faltante:** HTTP 500 con página HTML de ASP.NET MVC ("The parameters dictionary contains a null entry for parameter 'id'…").
- **Fechas** en formato `/Date(1351101517000)/` (ms Unix). Se convierten a ISO en hora de Perú.
- **Identificadores numéricos** (`CODIGO_UNICO`, `SEC_EJEC`): se normalizan a texto.
- **Relleno:** cada registro trae decenas de campos en `null`, `0` o `""`. `compact()` los elimina.
- **Búsqueda por subcadena contigua:** `HOSPITAL AYACUCHO` no encuentra `HOSPITAL DE AYACUCHO`.
- **Latencia:** ~0.1–0.3 s.

**Verificación:**

- CUI 2194487: Municipalidad Provincial de Lima, DESACTIVADO PERMANENTE, viable 2014-02-25.
- CUI 2222116: ACTIVO, con 12 años de historia, 27 meses, 2 contratos SEACE y 1 obra.
