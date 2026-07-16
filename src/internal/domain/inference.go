package domain

// Inference representa uma execução da inferência: uma unidade de trabalho com
// identidade própria e seu resultado.
type Inference struct {
	// ID é o identificador único da execução (UUID v7 — ordenável por tempo).
	ID string
	// Input são as variáveis de entrada originais.
	Input Facts
	// Output são as variáveis enriquecidas após a travessia (input + inferidas).
	Output Facts
}
