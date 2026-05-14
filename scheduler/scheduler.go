package main

import (
	"fmt"
	"time"
)

type Scheduler struct {
	interval time.Duration
	stopCh   chan bool
}

func NewScheduler(interval time.Duration) *Scheduler {
	return &Scheduler{
		interval: interval,
		stopCh:   make(chan bool),
	}
}

func (s *Scheduler) Start(jobs func()) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	fmt.Printf("⏰ 定时任务启动，间隔: %v\n", s.interval)

	go func() {
		for {
			select {
			case <-ticker.C:
				fmt.Printf("\n🕒 [%s] 执行定时任务...\n", time.Now().Format("15:04:05"))
				jobs()
			case <-s.stopCh:
				fmt.Println("\n⏹️ 定时任务已停止")
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	s.stopCh <- true
}

type TaskManager struct {
	tasks []Task
}

type Task struct {
	Name     string
	Function func() error
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks: make([]Task, 0),
	}
}

func (m *TaskManager) Register(name string, fn func() error) {
	m.tasks = append(m.tasks, Task{
		Name:     name,
		Function: fn,
	})
	fmt.Printf("✅ 任务已注册: %s\n", name)
}

func (m *TaskManager) ExecuteAll() error {
	fmt.Printf("\n📋 开始执行 %d 个任务...\n", len(m.tasks))

	for i, task := range m.tasks {
		fmt.Printf("\n[%d/%d] 执行任务: %s\n", i+1, len(m.tasks), task.Name)

		start := time.Now()
		if err := task.Function(); err != nil {
			fmt.Printf("❌ 任务失败: %v\n", err)
			return err
		}

		fmt.Printf("✅ 任务完成，耗时: %v\n", time.Since(start))
	}

	fmt.Println("\n🎉 所有任务执行完成！")
	return nil
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  财经UP主分析系统 - 定时任务管理器")
	fmt.Println("========================================")

	taskManager := NewTaskManager()

	taskManager.Register("数据采集", func() error {
		fmt.Println("  📥 从各平台采集数据...")
		time.Sleep(1 * time.Second)
		return nil
	})

	taskManager.Register("内容分析", func() error {
		fmt.Println("  🔍 分析UP主预测内容...")
		time.Sleep(2 * time.Second)
		return nil
	})

	taskManager.Register("生成报告", func() error {
		fmt.Println("  📊 生成分析报告...")
		time.Sleep(1 * time.Second)
		return nil
	})

	if err := taskManager.ExecuteAll(); err != nil {
		fmt.Printf("执行失败: %v\n", err)
	}

	scheduler := NewScheduler(5 * time.Minute)
	scheduler.Start(func() {
		taskManager.ExecuteAll()
	})

	time.Sleep(6 * time.Minute)
	scheduler.Stop()
}
