# ARA 780 — Restore Testado

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo ARA 780">

**Backup que já foi restaurado — abra o cofre e confira caixa por caixa, antes do dia do desastre.**

O ARA 780 confere o manifesto de um backup contra o restore de teste (só stdlib do Go): para cada arquivo, compara o SHA-256 esperado com o encontrado no restore e classifica **ok / corrompido / ausente**, destacando os críticos com problema. Ele calcula cobertura de arquivos e de bytes, tempo estimado de restore, RPO e há quanto tempo o restore foi testado pela última vez — e devolve nota 0–100, veredito e a lista de lacunas. Backup sem restore testado é só esperança. Local e privado: nada sai da máquina.

![print do interior do cofre](assets/print.png)

## Exemplo real (demo)

`./bin/ara780 demo` confere `exemplo/backup.json` (12 arquivos fictícios; um crítico não voltou, outro voltou corrompido):

```text
Restore testado — backup-2026-12-15 (criado em 2026-12-15T02:00:00-03:00)
Arquivos: 10 ok, 1 corrompido(s), 1 ausente(s) de 12 · cobertura 83.3% dos arquivos, 81.4% dos bytes (254.5 MiB de 312.5 MiB)
Nota 63/100 — backup não confiável: não conte com ele num desastre
Tempo de restore: registrado 184 s · estimado 7 s (a 40 MiB/s) · RPO 24 h · último teste há 25 dia(s)
  ✓ banco/clientes.sql           ok         checksum confere [crítico]
  ✓ banco/pedidos.sql            ok         checksum confere [crítico]
  ✗ banco/notas_fiscais.sql      ausente    não voltou no restore de teste [crítico]
  ✗ banco/pagamentos.sql         corrompido checksum diverge (esperado ef0a7ada…, encontrado 0f0a7ada…) [crítico]
  ...
Lacunas:
  ! banco/notas_fiscais.sql (CRÍTICO): ausente — não voltou no restore de teste
  ! banco/pagamentos.sql (CRÍTICO): corrompido — checksum diverge (esperado ef0a7ada…, encontrado 0f0a7ada…)
```

**Nota:** cobertura de arquivos, menos 10 por arquivo crítico com problema, menos 10 se o restore nunca foi testado ou o teste tem mais de 30 dias, menos 5 se o RPO passa de 24 h. Cobertura 100% com teste recente é **restore comprovado**; nota ≥70 é **restore com lacunas**; abaixo disso, **backup não confiável**.

![gráfico das prateleiras do cofre](assets/grafico.svg)

## O manifesto

```json
{"nome": "backup-2026-12-15", "criado_em": "2026-12-15T02:00:00-03:00",
 "ultimo_restore_testado": "2026-11-20", "rpo_horas": 24,
 "tempo_restore_registrado_s": 184,
 "arquivos": [
   {"caminho": "banco/clientes.sql", "bytes": 48234496,
    "sha256_esperado": "403e…", "sha256_encontrado": "403e…",
    "restaurado": true, "critico": true}]}
```

Hashes precisam ser SHA-256 hex de 64 caracteres; arquivo restaurado sem hash encontrado é manifesto inválido, não "ok". O ARA 780 confere o manifesto do seu restore de teste — quem restaura de verdade é o seu processo de backup.

## Como rodar (CLI)

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira chamada.

```bash
./bin/ara780 demo                            # confere o manifesto de exemplo
./bin/ara780 verificar exemplo/backup.json   # exit 2 se a nota for < 70
./bin/ara780 verificar --json backup.json    # relatório em JSON (CI/scripts)
cat backup.json | ./bin/ara780 verificar     # ou pelo stdin
./bin/ara780 grafico assets/grafico.svg      # regenera o cofre SVG (determinístico)
./bin/ara780 serve                           # interface web local
./bin/ara780 --version
```

## Interface web

`./bin/ara780 serve` abre o **interior do cofre de banco** em <http://127.0.0.1:7800>: porta redonda aberta com volante dourado, paredes de aço e prateleiras com uma caixa de arquivo por item do manifesto — faixa e luz de status verdes (ok), âmbar (corrompido) ou vermelhas (ausente). O livro de registro confere outro manifesto na hora.

API JSON (só localhost):

- `GET /api/health` → `{"ok":true,"agente":"ara780","versao":"1.0.0","porta":7800}`
- `GET /api/demo` → relatório da demo
- `POST /api/verificar` com `{"manifesto": {...}}` (ou o manifesto direto) → relatório completo (400 se inválido)

## Testes

```bash
make test    # go vet + go test ./... (11 testes: núcleo, lacunas, servidor)
make check   # testes + gráfico byte a byte + demo
```

## Privacidade

Tudo roda localmente: sem rede externa, sem CDN, sem telemetria e sem dependências. O servidor escuta só em `127.0.0.1:7800` e o manifesto do seu backup nunca sai da máquina.

## Licença

MIT © 2026 allyxzs. Família ARA 7xx — Engenharia & Qualidade.
