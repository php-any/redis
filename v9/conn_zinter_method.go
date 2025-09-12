package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnZInterMethod struct {
	source *v9src.Conn
}

func (h *ConnZInterMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.ZStore](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ZInter(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnZInterMethod) GetName() string            { return "zInter" }
func (h *ConnZInterMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnZInterMethod) GetIsStatic() bool          { return true }
func (h *ConnZInterMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnZInterMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnZInterMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
