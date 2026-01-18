package cli

import (
	"flac_to_mp3_converter/config"
	"flac_to_mp3_converter/converter"
	"flac_to_mp3_converter/utils"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/c-bata/go-prompt"
	"github.com/c-bata/go-prompt/completer"
)

type App struct {
	cfg *config.Config
}

func NewApp() *App {
	return &App{
		cfg: config.NewDefault(),
	}
}

func (a *App) Run() {
	fmt.Println("🎧 FLAC → MP3 конвертер для iPod")
	fmt.Println("Введите 'help' для списка команд.\n")

	p := prompt.New(
		a.executor,
		a.completer,
		prompt.OptionTitle("flac2mp3-cli"),
		prompt.OptionPrefix("flac2mp3> "),
		prompt.OptionCompletionWordSeparator(completer.FilePathCompletionSeparator),
	)

	p.Run()
}

func (a *App) executor(t string) {
	t = strings.TrimSpace(t)
	if t == "" {
		return
	}

	args := strings.Fields(t)
	cmd := args[0]

	switch cmd {
	case "set-input":
		if len(args) < 2 {
			fmt.Println("Использование: set-input <путь>")
			return
		}
		path := utils.ExpandPath(strings.Join(args[1:], " "))
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			fmt.Printf("❌ Путь не существует или не является папкой: %s\n", path)
			return
		}
		a.cfg.InputDir = path
		fmt.Printf("✅ Входная папка: %s\n", a.cfg.InputDir)

	case "set-output":
		if len(args) < 2 {
			fmt.Println("Использование: set-output <путь>")
			return
		}
		path := utils.ExpandPath(strings.Join(args[1:], " "))
		if err := os.MkdirAll(path, 0755); err != nil {
			fmt.Printf("❌ Не удалось создать/доступ к папке: %s (%v)\n", path, err)
			return
		}
		a.cfg.OutputDir = path
		fmt.Printf("✅ Выходная папка: %s\n", a.cfg.OutputDir)

	case "set-bitrate":
		if len(args) < 2 {
			fmt.Println("Доступные битрейты:", strings.Join(config.ValidBitrates, ", "))
			return
		}
		br := args[1]
		found := false
		for _, opt := range config.ValidBitrates {
			if opt == br {
				found = true
				break
			}
		}
		if !found {
			fmt.Printf("⚠️ Недопустимый битрейт. Доступные: %s\n", strings.Join(config.ValidBitrates, ", "))
			return
		}
		a.cfg.Bitrate = br
		fmt.Printf("✅ Битрейт: %s\n", a.cfg.Bitrate)

	case "set-threads":
		if len(args) < 2 {
			fmt.Println("Использование: set-threads <число>")
			return
		}
		var n int
		_, err := fmt.Sscanf(args[1], "%d", &n)
		if err != nil || n <= 0 {
			fmt.Println("❌ Неверное число потоков")
			return
		}
		a.cfg.Threads = n
		fmt.Printf("✅ Потоков: %d\n", a.cfg.Threads)

	case "show":
		fmt.Println("\n=== Текущая конфигурация ===")
		fmt.Printf("Входная папка:  %s\n", a.cfg.InputDir)
		fmt.Printf("Выходная папка: %s\n", a.cfg.OutputDir)
		fmt.Printf("Битрейт:        %s\n", a.cfg.Bitrate)
		fmt.Printf("Потоков:        %d\n", a.cfg.Threads)
		fmt.Println("============================\n")

	case "run":
		if !a.cfg.IsValid() {
			fmt.Println("❌ Укажите входную и выходную папки!")
			return
		}
		if _, err := exec.LookPath("ffmpeg"); err != nil {
			fmt.Println("❌ ffmpeg не найден. Установите его.")
			return
		}
		if err := converter.Run(a.cfg); err != nil {
			log.Printf("❌ Ошибка конвертации: %v", err)
		}

	case "help":
		a.printHelp()

	case "exit", "quit":
		fmt.Println("👋 До свидания!")
		os.Exit(0)

	default:
		fmt.Printf("Неизвестная команда: %s. Введите 'help' для справки.\n", cmd)
	}
}

func (a *App) completer(d prompt.Document) []prompt.Suggest {
	text := d.TextBeforeCursor()

	if strings.HasPrefix(text, "set-input ") || strings.HasPrefix(text, "set-output ") {
		return a.pathCompleter(d)
	}

	if strings.HasPrefix(d.GetWordBeforeCursor(), "set-bitrate") {
		var opts []prompt.Suggest
		for _, br := range config.ValidBitrates {
			opts = append(opts, prompt.Suggest{Text: br})
		}
		return opts
	}

	baseCmds := []prompt.Suggest{
		{Text: "set-input", Description: "Указать папку с FLAC"},
		{Text: "set-output", Description: "Указать папку для MP3"},
		{Text: "set-bitrate", Description: "Выбрать битрейт"},
		{Text: "set-threads", Description: "Число потоков"},
		{Text: "show", Description: "Показать настройки"},
		{Text: "run", Description: "Запустить конвертацию"},
		{Text: "help", Description: "Справка"},
		{Text: "exit", Description: "Выйти"},
	}

	return prompt.FilterHasPrefix(baseCmds, d.GetWordBeforeCursor(), true)
}

func (a *App) pathCompleter(d prompt.Document) []prompt.Suggest {
	path := d.TextBeforeCursor()
	lastSpace := strings.LastIndex(path, " ")
	if lastSpace == -1 {
		return nil
	}
	query := path[lastSpace+1:]

	if query == "" {
		query = "."
	}

	query = utils.ExpandPath(query)

	dir := filepath.Dir(query)
	prefix := filepath.Base(query)

	files, err := os.ReadDir(dir)
	if err != nil {
		return []prompt.Suggest{}
	}

	var suggestions []prompt.Suggest
	for _, f := range files {
		name := f.Name()
		if strings.HasPrefix(name, prefix) {
			fullPath := filepath.Join(dir, name)
			if f.IsDir() {
				fullPath += string(filepath.Separator)
			}
			suggestions = append(suggestions, prompt.Suggest{Text: fullPath})
		}
	}
	return suggestions
}

func (a *App) printHelp() {
	fmt.Println(`
Доступные команды:
  set-input <путь>    — указать папку с FLAC-файлами (с автодополнением!)
  set-output <путь>   — указать папку для MP3
  set-bitrate <битр>  — выбрать битрейт (128k, 192k, 320k и др.)
  set-threads <число> — количество потоков (по умолчанию = ядра CPU)
  show                — показать текущие настройки
  run                 — запустить конвертацию
  help                — эта справка
  exit / quit         — выйти
`)
}
