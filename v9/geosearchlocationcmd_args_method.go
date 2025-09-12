package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type GeoSearchLocationCmdArgsMethod struct {
	source *v9src.GeoSearchLocationCmd
}

func (h *GeoSearchLocationCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *GeoSearchLocationCmdArgsMethod) GetName() string               { return "args" }
func (h *GeoSearchLocationCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *GeoSearchLocationCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *GeoSearchLocationCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *GeoSearchLocationCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *GeoSearchLocationCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
