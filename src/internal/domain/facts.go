package domain

// Facts é o conjunto de variáveis manipulado pela inferência.
//
// Entra como o "input" da requisição e vai sendo enriquecido durante a
// travessia do grafo (working set / memória de trabalho do motor de
// inferência). Os valores admitidos são string, number (float64) e boolean,
// coerentes com o contrato de payload.
type Facts map[string]any

// Clone devolve uma cópia rasa dos fatos.
//
// É feita uma única vez, no início da inferência, para que o mapa fornecido
// pelo chamador nunca seja mutado. A partir daí, a travessia muta a cópia
// local in-place (ver Apply), evitando alocação por nó no hot path.
func (f Facts) Clone() Facts {
	if f == nil {
		return Facts{}
	}
	out := make(Facts, len(f))
	for k, v := range f {
		out[k] = v
	}
	return out
}

// Apply aplica o Result de um nó ao working set, mutando-o in-place.
//
// Regra de precedência (D-005): a chave inferida sobrescreve a chave homônima
// vinda do input — a política existe para derivar/atualizar fatos.
func (f Facts) Apply(result Facts) {
	for k, v := range result {
		f[k] = v
	}
}
