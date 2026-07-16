package domain

import "testing"

func TestFactsClone(t *testing.T) {
	orig := Facts{"age": 25.0, "name": "ana"}
	clone := orig.Clone()

	if len(clone) != len(orig) {
		t.Fatalf("clone com tamanho %d, esperado %d", len(clone), len(orig))
	}

	// Mutar o clone não pode afetar o original.
	clone["age"] = 99.0
	if orig["age"] != 25.0 {
		t.Fatalf("mutar clone afetou o original: %v", orig["age"])
	}
}

func TestFactsCloneNil(t *testing.T) {
	var f Facts
	clone := f.Clone()
	if clone == nil {
		t.Fatal("clone de Facts nil não deve ser nil")
	}
	if len(clone) != 0 {
		t.Fatalf("clone de nil deve ser vazio, veio %d", len(clone))
	}
}

func TestFactsApplyOverride(t *testing.T) {
	f := Facts{"approved": false, "age": 25.0}
	f.Apply(Facts{"approved": true, "segment": "prime"})

	if f["approved"] != true {
		t.Errorf("inferência deveria sobrescrever input: approved=%v", f["approved"])
	}
	if f["segment"] != "prime" {
		t.Errorf("chave inferida ausente: segment=%v", f["segment"])
	}
	if f["age"] != 25.0 {
		t.Errorf("chave preservada foi alterada: age=%v", f["age"])
	}
}
