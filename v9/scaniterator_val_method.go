package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanIteratorValMethod struct {
	source *v9src.ScanIterator
}

func (h *ScanIteratorValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanIteratorValMethod) GetName() string               { return "val" }
func (h *ScanIteratorValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanIteratorValMethod) GetIsStatic() bool             { return true }
func (h *ScanIteratorValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanIteratorValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanIteratorValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
