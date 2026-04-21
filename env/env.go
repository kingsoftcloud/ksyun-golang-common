package env

/**
 * @author chenxushao@kingsoft.com
 */
import (
	"flag"
	"fmt"
	"strings"
	"testing"
)

var (
	active Environment
	uat    Environment = &environment{value: "uat"}
	test   Environment = &environment{value: "test"}
	pro    Environment = &environment{value: "prod"}
	odr    Environment = &environment{value: "odr"}
)

var _ Environment = (*environment)(nil)

// Environment 环境配置
type Environment interface {
	Value() string
	IsUat() bool
	IsTest() bool
	IsProd() bool
	t()
}

type environment struct {
	value string
}

func (e *environment) Value() string {
	return e.value
}

func (e *environment) IsUat() bool {
	return e.value == "uat"
}

func (e *environment) IsTest() bool {
	return e.value == "test"
}

func (e *environment) IsProd() bool {
	return e.value == "prod" || e.value == "odr"
}

func (e *environment) t() {}

func init() {
	env := flag.String("env", "", "请输入运行环境:\n uat:本地环境\n test:测试环境\n  prod:正式环境\n")
	testing.Init()
	flag.Parse()

	fmt.Println("evnStr: " + strings.TrimSpace(*env))

	switch strings.ToLower(strings.TrimSpace(*env)) {
	case "uat":
		active = uat
	case "test":
		active = test
	case "prod":
		active = pro
	case "odr":
		active = odr
	default:
		active = uat
		fmt.Println("Warning: '-env or -env=' cannot be found, or it is illegal. The default uat' will be used.")
	}
}

// Active 当前配置的env
func Active() Environment {
	return active
}
