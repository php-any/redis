package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerClientSetInfoMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerClientSetInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[v9src.LibraryInfo](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ClientSetInfo(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerClientSetInfoMethod) GetName() string            { return "clientSetInfo" }
func (h *PipelinerClientSetInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerClientSetInfoMethod) GetIsStatic() bool          { return true }
func (h *PipelinerClientSetInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerClientSetInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerClientSetInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
