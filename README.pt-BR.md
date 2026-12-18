# ARA 1508 · Vacation Pay Planner

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1508 Vacation Pay Planner demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1508 logo" width="96" align="left">

**Uma faixa de calendário de praia para férias, terço, dias vendidos e décimo terceiro.**

O ARA 1508 planeja o dinheiro em volta do seu descanso: base de cálculo (salário mais média de adicionais), valor do dia, pagamento de férias, terço constitucional, dias vendidos (abono, até 10) com o próprio terço e décimo terceiro proporcional. Tudo roda na sua máquina: sem conta, sem telemetria, sem rede externa, zero dependências (só biblioteca padrão do Go).

<br clear="left">

![ARA 1508 interface](assets/print.png)

## O que faz

- **Férias + terço** — o valor do dia é base/30; o terço incide sobre os dias de férias tirados.
- **Dias vendidos (abono)** — até 10 dias convertidos em dinheiro, também com terço; férias + vendidos não passam de 30.
- **Décimo terceiro** — proporcional aos meses trabalhados (teto de 12), sobre a mesma base com média de adicionais.
- **Faixa trilíngue** — interface completa em inglês (padrão), português e espanhol, com seletor EN/PT/ES visível e preferência salva em `localStorage`. O herói é a faixa de 30 dias verde-água e areia.

![Gráfico gerado pelo próprio agent a partir da demo](assets/grafico.svg)

## Exemplo real (demo determinística)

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

## Como rodar

```console
./bin/ara1508 demo                     # demo offline determinística (dados fictícios)
./bin/ara1508 plan exemplo/vacation.json       # analisa seu próprio arquivo JSON
./bin/ara1508 grafico assets/grafico.svg
./bin/ara1508 serve                    # http://127.0.0.1:15080
make check                           # testes + diff do gráfico + demo + exemplo
```
Requer Go 1.22+. Zero dependências — só biblioteca padrão.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1508","porta":15080}`
- `GET /api/demo` → o resultado da demo determinística em JSON
- `POST /api/plan` → envie o mesmo formato JSON de `exemplo/vacation.json` e receba a análise

## Testes

`make check` roda a suíte completa numa cópia limpa: cálculos do núcleo,
validação, demo determinística, diff byte a byte do gráfico, o arquivo de
exemplo e as checagens trilíngues (mesmo conjunto de chaves i18n em EN/PT/ES,
seletor visível, preferência salva, três READMEs linkados).

## Privacidade

Tudo roda na sua máquina. O servidor escuta só em
`127.0.0.1:15080`; não há conta, telemetria, CDN nem chamada de rede externa.
Seus números nunca saem do computador.

## Limites honestos

**Ressalva honesta: esta é uma ferramenta educacional de planejamento, não é aconselhamento jurídico e não substitui advogado, contador ou órgão oficial.** Os valores são estimativas brutas: IR e INSS sobre férias/décimo terceiro, redução de férias por faltas e prazos de pagamento não são modelados. Confirme datas e valores com seu empregador ou profissional qualificado.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
