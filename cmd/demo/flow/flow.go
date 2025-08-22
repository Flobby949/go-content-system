package main

import (
	"encoding/json"
	"fmt"
	flowv1 "github.com/s8sg/goflow/flow/v1"
	goflow "github.com/s8sg/goflow/v1"
	"log"
	"math/rand"
	"strconv"
)

func Input(data []byte, option map[string][]string) ([]byte, error) {
	var input map[string]int
	if err := json.Unmarshal(data, &input); err != nil {
		return nil, err
	}
	outputInt := input["input"]
	return []byte(strconv.Itoa(outputInt)), nil
}

func AddOne(data []byte, option map[string][]string) ([]byte, error) {
	num, _ := strconv.Atoi(string(data))
	outputInt := num + rand.Intn(10) + 1
	fmt.Println("AddOne = ", outputInt)
	return []byte(strconv.Itoa(outputInt)), nil
}

func AddTwo(data []byte, option map[string][]string) ([]byte, error) {
	num, _ := strconv.Atoi(string(data))
	outputInt := num + rand.Intn(100) + 101
	fmt.Println("AddTwo = ", outputInt)
	return []byte(strconv.Itoa(outputInt)), nil
}

func Aggregator(data []byte, option map[string][]string) ([]byte, error) {
	fmt.Println("Aggregator = ", string(data))
	return data, nil
}

// Expand10 扩大10倍
func Expand10(data []byte, option map[string][]string) ([]byte, error) {
	num, _ := strconv.Atoi(string(data))
	outputInt := num * 10
	fmt.Println("Expand10 = ", outputInt)
	return []byte(strconv.Itoa(outputInt)), nil
}

// Expand100 扩大100倍
func Expand100(data []byte, option map[string][]string) ([]byte, error) {
	num, _ := strconv.Atoi(string(data))
	outputInt := num * 100
	fmt.Println("Expand100 = ", outputInt)
	return []byte(strconv.Itoa(outputInt)), nil
}

func Output(data []byte, option map[string][]string) ([]byte, error) {
	fmt.Println("data = ", string(data))
	return []byte("ok"), nil
}

func simpleFlow(flow *flowv1.Workflow, context *flowv1.Context) error {
	dag := flow.Dag()
	// 构建节点
	dag.Node("input", Input)
	dag.Node("add-one", AddOne)
	dag.Node("add-two", AddTwo)
	dag.Node("output", Output)
	// 构建依赖关系
	dag.Edge("input", "add-one")
	dag.Edge("add-one", "add-two")
	dag.Edge("add-two", "output")

	return nil
}

func complexFlow(flow *flowv1.Workflow, context *flowv1.Context) error {
	dag := flow.Dag()
	// 构建节点
	dag.Node("input", Input)
	dag.Node("add-one", AddOne)
	dag.Node("add-two", AddTwo)
	// 聚合操作，会等待前面节点的结果，并处理
	dag.Node("aggregator", Aggregator, flowv1.Aggregator(func(m map[string][]byte) ([]byte, error) {
		a, _ := strconv.Atoi(string(m["add-one"]))
		b, _ := strconv.Atoi(string(m["add-two"]))
		num := a + b
		return []byte(strconv.Itoa(num)), nil
	}))
	// 条件分支
	branches := dag.ConditionalBranch("judge", []string{
		"moreThan", "lessThan",
	},
		func(bytes []byte) []string {
			// 分支判断业务
			num, _ := strconv.Atoi(string(bytes))
			fmt.Println("ConditionalBranch = ", num)
			if num > 150 {
				return []string{"moreThan"}
			}
			return []string{"lessThan"}
		}, flowv1.Aggregator(func(m map[string][]byte) ([]byte, error) {
			// 分支不会收集结果，使用聚合器自己收集
			if v, ok := m["moreThan"]; ok {
				log.Println("moreThan")
				return v, nil
			}
			if v, ok := m["lessThan"]; ok {
				log.Println("lessThan")
				return v, nil
			}
			return nil, nil
		}))

	branches["moreThan"].Node("expand10", Expand10)
	branches["lessThan"].Node("expand100", Expand100)
	dag.Node("output", Output)

	// 构建依赖关系
	dag.Edge("input", "add-one")
	dag.Edge("input", "add-two")
	dag.Edge("add-one", "aggregator")
	dag.Edge("add-two", "aggregator")

	dag.Edge("aggregator", "judge")
	dag.Edge("judge", "output")

	return nil
}

func main() {
	fs := goflow.FlowService{
		Port:              8080,
		RedisURL:          "localhost:6379",
		WorkerConcurrency: 5,
	}

	if err := fs.Register("simple-flow", simpleFlow); err != nil {
		panic(err)
	}
	if err := fs.Register("complex-flow", complexFlow); err != nil {
		panic(err)
	}
	if err := fs.Start(); err != nil {
		panic(err)
	}

}
