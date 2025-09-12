package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanIteratorNextMethod struct {
	source *v9src.ScanIterator
}

func (h *ScanIteratorNextMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.Next(ctx.GoContext())
	return data.NewAnyValue(ret0), nil
}

func (h *ScanIteratorNextMethod) GetName() string            { return "next" }
func (h *ScanIteratorNextMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ScanIteratorNextMethod) GetIsStatic() bool          { return true }
func (h *ScanIteratorNextMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ScanIteratorNextMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ScanIteratorNextMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
