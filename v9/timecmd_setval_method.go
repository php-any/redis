package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type TimeCmdSetValMethod struct {
	source *v9src.TimeCmd
}

func (h *TimeCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[time.Time](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *TimeCmdSetValMethod) GetName() string            { return "setVal" }
func (h *TimeCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *TimeCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *TimeCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *TimeCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *TimeCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
