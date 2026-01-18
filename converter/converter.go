package converter

import (
	"flac_to_mp3_converter/config"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/schollz/progressbar/v3"
)

func Run(cfg *config.Config) error {
	log.Println("🔍 Сканирование FLAC-файлов...")
	var flacFiles []string
	err := filepath.Walk(cfg.InputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.ToLower(filepath.Ext(path)) == ".flac" {
			flacFiles = append(flacFiles, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("ошибка сканирования: %w", err)
	}

	if len(flacFiles) == 0 {
		fmt.Println("📭 Нет FLAC-файлов для конвертации.")
		return nil
	}

	fmt.Printf("✅ Найдено %d файлов. Запуск...\n", len(flacFiles))

	jobs := make(chan string, len(flacFiles))
	results := make(chan bool, len(flacFiles))

	bar := progressbar.Default(int64(len(flacFiles)), "Конвертация")

	var wg sync.WaitGroup
	for i := 0; i < cfg.Threads; i++ {
		wg.Add(1)
		go conversionWorker(cfg.InputDir, cfg.OutputDir, cfg.Bitrate, jobs, results, &wg)
	}

	for _, f := range flacFiles {
		jobs <- f
	}
	close(jobs)

	go func() {
		for range results {
			bar.Add(1)
		}
	}()

	wg.Wait()
	close(results)
	fmt.Println("\n🎉 Конвертация завершена!")
	return nil
}

func conversionWorker(inputDir, outputDir, bitrate string, jobs <-chan string, results chan<- bool, wg *sync.WaitGroup) {
	defer wg.Done()
	for path := range jobs {
		relPath, err := filepath.Rel(inputDir, path)
		if err != nil {
			log.Printf("⚠️ rel path error: %v", err)
			results <- false
			continue
		}

		mp3Path := filepath.Join(outputDir, strings.TrimSuffix(relPath, ".flac")+".mp3")
		if err := os.MkdirAll(filepath.Dir(mp3Path), 0755); err != nil {
			log.Printf("❌ mkdir error: %v", err)
			results <- false
			continue
		}

		if _, err := os.Stat(mp3Path); err == nil {
			results <- true
			continue
		}

		cmd := exec.Command("ffmpeg",
			"-i", path,
			"-b:a", bitrate,
			"-map_metadata", "0",
			"-id3v2_version", "3",
			"-y", "-hide_banner", "-loglevel", "error",
			mp3Path,
		)

		if err := cmd.Run(); err != nil {
			log.Printf("❌ ffmpeg error for %s: %v", path, err)
			results <- false
		} else {
			results <- true
		}
	}
}
