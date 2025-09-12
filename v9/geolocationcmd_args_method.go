package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoLocationCmdArgsMethod struct {
	source *v9src.GeoLocationCmd
}

func (h *GeoLocationCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoLocationCmdArgsMethod) GetName() string               { return "args" }
func (h *GeoLocationCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoLocationCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *GeoLocationCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoLocationCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoLocationCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
