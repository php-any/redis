package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerXClaimMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerXClaimMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XClaimArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XClaim(ctx.GoContext(), param1)
	return data.NewClassValue(NewXMessageSliceCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerXClaimMethod) GetName() string            { return "xClaim" }
func (h *PipelinerXClaimMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerXClaimMethod) GetIsStatic() bool          { return true }
func (h *PipelinerXClaimMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerXClaimMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerXClaimMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
