package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoPosCmdValMethod struct {
	source *v9src.GeoPosCmd
}

func (h *GeoPosCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoPosCmdValMethod) GetName() string               { return "val" }
func (h *GeoPosCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoPosCmdValMethod) GetIsStatic() bool             { return true }
func (h *GeoPosCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoPosCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoPosCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
