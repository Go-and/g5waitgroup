package main

import (
    "errors"
    "fmt"
    "sync"
    "time"
)

func main() {
    var wg sync.WaitGroup
    var mu sync.Mutex // Мьютекс для безопасного доступа к общим данным
    
    tasks := []string{"task1", "task2", "task3", "task4", "task5"}
    results := make([]string, 0)
    errorsList := make([]error, 0)
    
    fmt.Printf("Обрабатываем %d задач...\n", len(tasks))
    
    for i, task := range tasks {
        wg.Add(1)
        
        go func(taskID int, taskName string) {
            defer wg.Done()
            
            // Выполняем задачу
            result, err := processTask(taskID, taskName)
            
            // Безопасно записываем результаты
            mu.Lock()
            if err != nil {
                errorsList = append(errorsList, err)
            } else {
                results = append(results, result)
            }
            mu.Unlock()
            
        }(i, task) // Передаем параметры в горутину
    }
    
    // Ждем завершения всех горутин
    wg.Wait()
    
    // Выводим результаты
    fmt.Printf("\nУспешно выполнено: %d задач\n", len(results))
    fmt.Printf("С ошибками: %d задач\n", len(errorsList))
    
    fmt.Println("\nРезультаты:")
    for _, result := range results {
        fmt.Println("  ✓", result)
    }
    
    if len(errorsList) > 0 {
        fmt.Println("\nОшибки:")
        for _, err := range errorsList {
            fmt.Println("  ✗", err.Error())
        }
    }
}

func processTask(id int, name string) (string, error) {
    // Имитируем работу
    time.Sleep(time.Duration(id+1) * 500 * time.Millisecond)
    
    // Имитируем случайные ошибки
    if id%3 == 0 {
        return "", errors.New(fmt.Sprintf("Задача '%s' завершилась с ошибкой", name))
    }
    
    return fmt.Sprintf("Задача '%s' выполнена успешно", name), nil
}