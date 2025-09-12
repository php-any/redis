package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientFTAliasDelMethod struct {
	source *v9src.Client
}

func (h *ClientFTAliasDelMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FTAliasDel(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientFTAliasDelMethod) GetName() string            { return "fTAliasDel" }
func (h *ClientFTAliasDelMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientFTAliasDelMethod) GetIsStatic() bool          { return true }
func (h *ClientFTAliasDelMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientFTAliasDelMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientFTAliasDelMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
