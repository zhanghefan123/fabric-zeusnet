package fileop

import (
	"bufio"
	"fmt"
	"os"
)

// WriteStringIntoFile 将 strings 写入到文件之中
func WriteStringIntoFile(filePath string, content string) (err error) {
	fileHandle, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return fmt.Errorf("WriteStringsIntoFile: %w", err)
	}
	defer func() {
		closeErr := fileHandle.Close()
		if err == nil {
			err = closeErr
		}
	}()
	// 进行实际的内容的写入
	_, err = fileHandle.WriteString(content)
	if err != nil {
		return fmt.Errorf("WriteStringsIntoFile: %w", err)
	}
	return nil
}

// ReadLines reads all lines of the file.
func ReadLines(path string) (result []string, err error) {
	// 创建文件handle和最终结果
	var file *os.File
	var lines []string
	// 为文件handle赋值
	file, err = os.Open(path)
	// 如果出现错误
	if err != nil {
		return nil, fmt.Errorf("error while open file: %w", err)
	}
	// 最后进行文件的关闭
	defer func() {
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
	}()
	// 进行循环的一行一行的读取
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}
