package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanIteratorErrMethod struct {
	source *v9src.ScanIterator
}

func (h *ScanIteratorErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanIteratorErrMethod) GetName() string               { return "err" }
func (h *ScanIteratorErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanIteratorErrMethod) GetIsStatic() bool             { return true }
func (h *ScanIteratorErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanIteratorErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanIteratorErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
