package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoPosCmdArgsMethod struct {
	source *v9src.GeoPosCmd
}

func (h *GeoPosCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoPosCmdArgsMethod) GetName() string               { return "args" }
func (h *GeoPosCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoPosCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *GeoPosCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoPosCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoPosCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
