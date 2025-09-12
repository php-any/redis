package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoLocationCmdValMethod struct {
	source *v9src.GeoLocationCmd
}

func (h *GeoLocationCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoLocationCmdValMethod) GetName() string               { return "val" }
func (h *GeoLocationCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoLocationCmdValMethod) GetIsStatic() bool             { return true }
func (h *GeoLocationCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoLocationCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoLocationCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
