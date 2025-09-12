package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientXClaimMethod struct {
	source *v9src.Client
}

func (h *ClientXClaimMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XClaimArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XClaim(ctx.GoContext(), param1)
	return data.NewClassValue(NewXMessageSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ClientXClaimMethod) GetName() string            { return "xClaim" }
func (h *ClientXClaimMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientXClaimMethod) GetIsStatic() bool          { return true }
func (h *ClientXClaimMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientXClaimMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientXClaimMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
