package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientXAutoClaimMethod struct {
	source *v9src.Client
}

func (h *ClientXAutoClaimMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XAutoClaimArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XAutoClaim(ctx.GoContext(), param1)
	return data.NewClassValue(NewXAutoClaimCmdClassFrom(ret0), ctx), nil
}

func (h *ClientXAutoClaimMethod) GetName() string            { return "xAutoClaim" }
func (h *ClientXAutoClaimMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientXAutoClaimMethod) GetIsStatic() bool          { return true }
func (h *ClientXAutoClaimMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientXAutoClaimMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientXAutoClaimMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
