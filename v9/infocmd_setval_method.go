package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdSetValMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[map[string]map[string]string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *InfoCmdSetValMethod) GetName() string            { return "setVal" }
func (h *InfoCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *InfoCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *InfoCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *InfoCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *InfoCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
