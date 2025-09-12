package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoPosCmdNameMethod struct {
	source *v9src.GeoPosCmd
}

func (h *GeoPosCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoPosCmdNameMethod) GetName() string               { return "name" }
func (h *GeoPosCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoPosCmdNameMethod) GetIsStatic() bool             { return true }
func (h *GeoPosCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoPosCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoPosCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
