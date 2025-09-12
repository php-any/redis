package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdFullNameMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ClusterLinksCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ClusterLinksCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClusterLinksCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ClusterLinksCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClusterLinksCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClusterLinksCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
