package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoSearchLocationCmdNameMethod struct {
	source *v9src.GeoSearchLocationCmd
}

func (h *GeoSearchLocationCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoSearchLocationCmdNameMethod) GetName() string               { return "name" }
func (h *GeoSearchLocationCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoSearchLocationCmdNameMethod) GetIsStatic() bool             { return true }
func (h *GeoSearchLocationCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoSearchLocationCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoSearchLocationCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
