package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClusterLinksCmdSetValMethod struct {
	source *v9src.ClusterLinksCmd
}

func (h *ClusterLinksCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[[]v9src.ClusterLink](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *ClusterLinksCmdSetValMethod) GetName() string            { return "setVal" }
func (h *ClusterLinksCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClusterLinksCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *ClusterLinksCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ClusterLinksCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ClusterLinksCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
