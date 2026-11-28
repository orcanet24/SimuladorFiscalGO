# Desvíos registrados respecto de la referencia Python

Los dorados de `testdata/golden/` se generaron con el arnés Python de
referencia (`fiscalsim`), que no vive en este repositorio. Cuando el simulador
Go se aparta a propósito de esa referencia, la diferencia se anota aquí y queda
fijada por las pruebas doradas afectadas.

Regla: **un desvío sólo se registra cuando la referencia reproduce un defecto
que rompe una venta real.** No se registran diferencias de formato ni de
redondeo.

## 1. Prefijo de exento en TFHKA (2026-11-28)

**Qué hacía la referencia.** `protocol.py:parse_tfhka_command` empieza con
`data.strip()`. En TFHKA el primer carácter del renglón es el prefijo de
impuesto, y un espacio significa **exento**:

```
    1.000      5.00ARTICULO EXENTO
```

Con `strip()` ese renglón queda `1.000      5.00ARTICULO EXENTO`, no se
reconoce y la impresora contesta `ERROR|0x50|Comando desconocido`. En la prueba
de punta a punta con ERPGo, una venta de carnicería (carne, pollo: todos
exentos) se cobraba y **el documento fiscal no se emitía**.

**Qué hace el simulador Go.** `protocol.NormalizeCommandLine` recorta sólo el
final de línea (`strings.TrimRight(linea, " \t\r\n")`) y conserva el espacio
inicial. Lo usan los cuatro puntos de entrada: el parser, el POST
`/api/command`, la consola serial y el servidor TCP. El renglón exento entra
como `ITEM` con tasa 0, imprime su línea `EX` y suma a `BASE EXENTA`.

**Consecuencia esperada en los dorados.** Los registros afectados se
regeneraron desde el simulador Go y se revisaron a mano:

`commands_tfhka.jsonl`

| i | comando | antes | ahora |
|---|---|---|---|
| 6 | `    1.000      5.00ARTICULO EXENTO` | `ERROR\|0x50\|Comando desconocido` | `0\|Item\|ARTICULO EXENTO\|1.000\|5.00\|0.00\|5.00` |
| 7 | `3` (subtotal) | `… = 231.50` | `… = 236.50` (entra la base exenta 5.00) |
| 8 | `1001031.00` | `Pendiente: -799.50` | `Pendiente: -794.50` |
| 9 | `101` (cierre) | `Total: 231.50` | `Total: 236.50` |
| 10-12 | `S1`, `U0X`, `U0Z` | ventas `231.50` | ventas `236.50` (el IVA no cambia: 39.20) |
| 62 | ` basura ` | `Comando desconocido` | `Item format invalid` — un renglón que empieza con espacio **es** un renglón de artículo; éste no llega al ancho mínimo de 20 caracteres |

`paper_jobs_tfhka.jsonl`

| i | qué cambia |
|---|---|
| 6 | el renglón exento `PAN CASERO` ya se imprime (`4.000 PAN CASERO  1.20  EX  4.80`) |
| 7-9 | subtotal y total del ticket: `49,50` con `BASE EXENTA: 4,80` |
| 22-23 | Reporte X/Z: `EXENTO: 4,80`, totales `79,50` |

**Cómo se regeneraron.** Se volcó la salida actual del simulador Go para el
corpus de `golden_test.go` y se reemplazaron únicamente los registros cuyo valor
cambió (8 en comandos, 6 en el ticket), conservando el formato del generador
Python. El `git diff` de esos dos archivos no toca ningún otro registro.

**Qué NO cambia.** Los dorados de Hasar, Bixolon y Epson (que ya enviaban el
tipo de impuesto como palabra `exempt`) y las pruebas de `internal/render`.
