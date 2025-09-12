package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoSearchLocationCmdValMethod struct {
	source *v9src.GeoSearchLocationCmd
}

func (h *GeoSearchLocationCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoSearchLocationCmdValMethod) GetName() string               { return "val" }
func (h *GeoSearchLocationCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoSearchLocationCmdValMethod) GetIsStatic() bool             { return true }
func (h *GeoSearchLocationCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoSearchLocationCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoSearchLocationCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
