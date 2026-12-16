package main

import "encoding/json"

// ManifestoDemo é idêntico a exemplo/backup.json (conferido em teste):
// 12 arquivos fictícios, 1 crítico ausente e 1 crítico corrompido.
const ManifestoDemo = `{"arquivos": [{"bytes": 48234496, "caminho": "banco/clientes.sql", "critico": true, "restaurado": true, "sha256_encontrado": "403ef38c395ff70377f6348946552900f24e0d3b080cdf5109aa59b020be63ab", "sha256_esperado": "403ef38c395ff70377f6348946552900f24e0d3b080cdf5109aa59b020be63ab"}, {"bytes": 96468992, "caminho": "banco/pedidos.sql", "critico": true, "restaurado": true, "sha256_encontrado": "cc45c7185e21199a4777a35b11a29a7d5da71102e09737bed6329a6bb7c39252", "sha256_esperado": "cc45c7185e21199a4777a35b11a29a7d5da71102e09737bed6329a6bb7c39252"}, {"bytes": 12582912, "caminho": "banco/produtos.sql", "critico": false, "restaurado": true, "sha256_encontrado": "fee3d205b6df7ec716ce32217907a906cb6edb45b48623e7c3691adf4321b710", "sha256_esperado": "fee3d205b6df7ec716ce32217907a906cb6edb45b48623e7c3691adf4321b710"}, {"bytes": 8388608, "caminho": "banco/usuarios.sql", "critico": true, "restaurado": true, "sha256_encontrado": "6fe05f936529b5d0e9c91f6d1241af67ce5b1aff31f30277b1bd365963cc4158", "sha256_esperado": "6fe05f936529b5d0e9c91f6d1241af67ce5b1aff31f30277b1bd365963cc4158"}, {"bytes": 20971520, "caminho": "banco/estoque.sql", "critico": false, "restaurado": true, "sha256_encontrado": "f733619568e9e48306ead2094a8e9f954375e8f604cf44856dabecbe3f710b09", "sha256_esperado": "f733619568e9e48306ead2094a8e9f954375e8f604cf44856dabecbe3f710b09"}, {"bytes": 33554432, "caminho": "banco/notas_fiscais.sql", "critico": true, "restaurado": false, "sha256_encontrado": "", "sha256_esperado": "1e4fe961007c31a5852767a512e8d93d8ec982181313b2553619840d1bfbc216"}, {"bytes": 27262976, "caminho": "banco/pagamentos.sql", "critico": true, "restaurado": true, "sha256_encontrado": "0f0a7ada4893302a4b9615ac429848ec9e0ff69b9f368fcb0fc40a64238f4994", "sha256_esperado": "ef0a7ada4893302a4b9615ac429848ec9e0ff69b9f368fcb0fc40a64238f4994"}, {"bytes": 10485760, "caminho": "banco/enderecos.sql", "critico": false, "restaurado": true, "sha256_encontrado": "2b1165f463c1149e7a44a7f371b74d07fbd78d29940900cb800235770ea607b1", "sha256_esperado": "2b1165f463c1149e7a44a7f371b74d07fbd78d29940900cb800235770ea607b1"}, {"bytes": 2097152, "caminho": "banco/categorias.sql", "critico": false, "restaurado": true, "sha256_encontrado": "d3faa3bece5fd90bd86114a90f6dab1f22926d116ebfc4627fa5873eaaa507ff", "sha256_esperado": "d3faa3bece5fd90bd86114a90f6dab1f22926d116ebfc4627fa5873eaaa507ff"}, {"bytes": 4194304, "caminho": "banco/cupons.sql", "critico": false, "restaurado": true, "sha256_encontrado": "c5e2971362c5e22f73b0141ac5163626a4252ba33c4647e7b6544459de685f71", "sha256_esperado": "c5e2971362c5e22f73b0141ac5163626a4252ba33c4647e7b6544459de685f71"}, {"bytes": 62914560, "caminho": "banco/auditoria.sql", "critico": false, "restaurado": true, "sha256_encontrado": "0225d66e69618fa5969c0e22e2e1109cdea794e3390760ed95d8bd55ab09af10", "sha256_esperado": "0225d66e69618fa5969c0e22e2e1109cdea794e3390760ed95d8bd55ab09af10"}, {"bytes": 524288, "caminho": "config/config.sql", "critico": true, "restaurado": true, "sha256_encontrado": "166d2169bd9f1f4c378bfbf224e608656be074f15c6c334ef5be481f28810758", "sha256_esperado": "166d2169bd9f1f4c378bfbf224e608656be074f15c6c334ef5be481f28810758"}], "criado_em": "2026-12-15T02:00:00-03:00", "nome": "backup-2026-12-15", "rpo_horas": 24, "tempo_restore_registrado_s": 184, "ultimo_restore_testado": "2026-11-20"}`

func RelatorioDemo() Relatorio {
	var m Manifesto
	if err := json.Unmarshal([]byte(ManifestoDemo), &m); err != nil {
		panic(err)
	}
	rel, err := Verificar(m)
	if err != nil {
		panic(err)
	}
	return rel
}
