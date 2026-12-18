# ARA 1508 · Vacation Pay Planner

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1508 Vacation Pay Planner demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1508 logo" width="96" align="left">

**Una franja de calendario de playa para vacaciones, el tercio, días vendidos y aguinaldo.**

ARA 1508 planifica el dinero alrededor de tu descanso: base de cálculo (salario más promedio de recargos), valor del día, pago de vacaciones, tercio constitucional, días vendidos (hasta 10) con su propio tercio y aguinaldo proporcional. Todo se ejecuta en tu máquina: sin cuenta, sin telemetría, sin red externa, cero dependencias (solo biblioteca estándar de Go).

<br clear="left">

![ARA 1508 interface](assets/print.png)

## Qué hace

- **Vacaciones + tercio** — el valor del día es base/30; el tercio se aplica a los días de vacaciones tomados.
- **Días vendidos** — hasta 10 días convertidos en dinero, también con tercio; vacaciones + vendidos no superan 30.
- **Aguinaldo** — proporcional a los meses trabajados (tope de 12), sobre la misma base con promedio de recargos.
- **Franja trilingüe** — interfaz completa en inglés (predeterminado), portugués y español, con selector EN/PT/ES visible y preferencia guardada en `localStorage`. El héroe es la franja de 30 días turquesa y arena.

![Gráfico generado por el propio agente desde la demo](assets/grafico.svg)

## Ejemplo real (demo determinista)

```console
$ ./bin/ara1508 demo
{
  "basePay": 3900,
  "dailyRate": 130,
  "vacationPay": 2600,
  "oneThird": 866.67,
  "soldDaysPay": 1733.33,
  "thirteenth": 3900,
  "total": 9100,
  "restDays": 20,
  "flags": [
    "sell_max",
    "extras_included",
    "full_thirteenth"
  ],
  "rows": [
    {
      "component": "vacation",
      "basis": 20,
      "value": 2600
    },
    {
      "component": "one_third",
      "basis": 20,
      "value": 866.67
    },
    {
      "component": "sold_days",
      "basis": 10,
      "value": 1733.33
    },
    {
      "component": "thirteenth",
      "basis": 12,
      "value": 3900
    }
  ]
}
```

## Cómo ejecutar

```console
./bin/ara1508 demo                     # demo offline determinista (datos ficticios)
./bin/ara1508 plan exemplo/vacation.json       # analiza tu propio archivo JSON
./bin/ara1508 grafico assets/grafico.svg
./bin/ara1508 serve                    # http://127.0.0.1:15080
make check                           # pruebas + diff del gráfico + demo + ejemplo
```
Requiere Go 1.22+. Cero dependencias — solo biblioteca estándar.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1508","porta":15080}`
- `GET /api/demo` → el resultado de la demo determinista en JSON
- `POST /api/plan` → envía el mismo formato JSON de `exemplo/vacation.json` y recibe el análisis

## Pruebas

`make check` ejecuta la suite completa en una copia limpia: cálculos del
núcleo, validación, demo determinista, diff byte a byte del gráfico, el
archivo de ejemplo y las comprobaciones trilingües (mismo conjunto de claves
i18n en EN/PT/ES, selector visible, preferencia guardada, tres README enlazados).

## Privacidad

Todo se ejecuta en tu máquina. El servidor escucha solo en
`127.0.0.1:15080`; no hay cuenta, telemetría, CDN ni llamadas de red externa.
Tus números nunca salen de la computadora.

## Límites honestos

**Aviso honesto: esta es una herramienta educativa de planificación, no es asesoramiento legal y no sustituye a un abogado, contador u organismo oficial.** Los valores son estimaciones brutas: impuestos y seguridad social sobre vacaciones/aguinaldo, reducción de vacaciones por ausencias y plazos de pago no están modelados. Confirma fechas y montos con tu empleador o un profesional cualificado.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
