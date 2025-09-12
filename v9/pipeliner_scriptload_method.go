package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerScriptLoadMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerScriptLoadMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ScriptLoad(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerScriptLoadMethod) GetName() string            { return "scriptLoad" }
func (h *PipelinerScriptLoadMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerScriptLoadMethod) GetIsStatic() bool          { return true }
func (h *PipelinerScriptLoadMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerScriptLoadMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerScriptLoadMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
