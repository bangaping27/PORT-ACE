package ui

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"sync"
	"time"

	"portbar/scanner"

	"github.com/atotto/clipboard"
	"github.com/getlantern/systray"
	"golang.org/x/sys/windows/registry"
)

//go:embed icon.ico
var iconData []byte

const (
	MAX_DISPLAY_ITEMS = 20
)

type PortItem struct {
	Menu            *systray.MenuItem
	PidMenu         *systray.MenuItem
	CopyUrlMenu     *systray.MenuItem
	OpenBrowserMenu *systray.MenuItem
	KillMenu        *systray.MenuItem
	Pid             int32
	Port            uint32
	Title           string
}

type FilterType string

const (
	FilterAll    FilterType = "Show All"
	FilterDev    FilterType = "Dev Tools"
	FilterInfra  FilterType = "Infrastructure"
	FilterDocker FilterType = "Docker Containers"
)

var (
	menuMutex     sync.Mutex
	displayItems  []*PortItem
	currentFilter FilterType = FilterAll

	// Filter Menus
	filterAllMenu    *systray.MenuItem
	filterDevMenu    *systray.MenuItem
	filterInfraMenu  *systray.MenuItem
	filterDockerMenu *systray.MenuItem
)

func Run() {
	systray.Run(onReady, onExit)
}

func createPortItem() *PortItem {
	menu := systray.AddMenuItem("Empty", "")
	pidMenu := menu.AddSubMenuItem("PID 0", "")
	pidMenu.Disable()

	copyUrlMenu := menu.AddSubMenuItem("Copy URL", "")
	openBrowserMenu := menu.AddSubMenuItem("Open in Browser", "")
	killMenu := menu.AddSubMenuItem("Force Kill Process", "")

	pi := &PortItem{
		Menu:            menu,
		PidMenu:         pidMenu,
		CopyUrlMenu:     copyUrlMenu,
		OpenBrowserMenu: openBrowserMenu,
		KillMenu:        killMenu,
	}

	go handleKill(pi)
	go handleCopyUrl(pi)
	go handleOpenBrowser(pi)
	return pi
}

func handleKill(pi *PortItem) {
	for range pi.KillMenu.ClickedCh {
		if pi.KillMenu.Disabled() {
			continue
		}

		menuMutex.Lock()
		pid := pi.Pid
		title := pi.Title
		menuMutex.Unlock()

		if pid == 0 || pid == 4 {
			continue
		}

		pi.Menu.SetTitle(fmt.Sprintf("[Killed] %s", title))
		pi.KillMenu.Disable()

		cmd := exec.Command("taskkill", "/F", "/PID", fmt.Sprintf("%d", pid))
		err := cmd.Run()
		if err != nil {
			log.Printf("Failed to kill PID %d: %v\n", pid, err)
			pi.Menu.SetTitle(fmt.Sprintf("[Failed] %s", title))
			pi.KillMenu.Enable()
		}
	}
}

func handleCopyUrl(pi *PortItem) {
	for range pi.CopyUrlMenu.ClickedCh {
		menuMutex.Lock()
		port := pi.Port
		menuMutex.Unlock()

		if port == 0 {
			continue
		}

		url := fmt.Sprintf("http://127.0.0.1:%d", port)
		err := clipboard.WriteAll(url)
		if err != nil {
			log.Printf("Failed to copy URL for port %d: %v\n", port, err)
		}
	}
}

func handleOpenBrowser(pi *PortItem) {
	for range pi.OpenBrowserMenu.ClickedCh {
		menuMutex.Lock()
		port := pi.Port
		menuMutex.Unlock()

		if port == 0 {
			continue
		}

		url := fmt.Sprintf("http://127.0.0.1:%d", port)
		
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.Command("cmd", "/c", "start", url)
		} else if runtime.GOOS == "linux" {
			cmd = exec.Command("xdg-open", url)
		} else if runtime.GOOS == "darwin" {
			cmd = exec.Command("open", url)
		}
		
		if cmd != nil {
			err := cmd.Run()
			if err != nil {
				log.Printf("Failed to open browser for port %d: %v\n", port, err)
			}
		}
	}
}

func onReady() {
	log.Printf("onReady start (icon data size: %d bytes)", len(iconData))
	if len(iconData) == 0 {
		log.Println("Warning: iconData is empty, system tray icon may not display")
	}

	// Use a small retry mechanism to handle potential race conditions during boot
	go func() {
		for i := 0; i < 3; i++ {
			systray.SetIcon(iconData)
			time.Sleep(500 * time.Millisecond)
		}
	}()

	systray.SetTitle("PORTACE")
	systray.SetTooltip("Smart Windows Port Manager")

	// Title Label
	titleLbl := systray.AddMenuItem("Open Ports", "")
	titleLbl.Disable()
	systray.AddSeparator()

	// Pre-allocate Display Items (Max 20)
	for i := 0; i < MAX_DISPLAY_ITEMS; i++ {
		pi := createPortItem()
		pi.Menu.Hide()
		displayItems = append(displayItems, pi)
	}

	systray.AddSeparator()

	// Filters
	filterLbl := systray.AddMenuItem("Filters", "")
	filterLbl.Disable()

	filterAllMenu = systray.AddMenuItem(string(FilterAll), "Show all active ports")
	filterDevMenu = systray.AddMenuItem(string(FilterDev), "Show node, python, go, etc.")
	filterInfraMenu = systray.AddMenuItem(string(FilterInfra), "Show redis, postgres, nginx, etc.")
	filterDockerMenu = systray.AddMenuItem(string(FilterDocker), "Show forwarded docker ports")

	updateFilterChecks()

	go handleFilter(filterAllMenu, FilterAll)
	go handleFilter(filterDevMenu, FilterDev)
	go handleFilter(filterInfraMenu, FilterInfra)
	go handleFilter(filterDockerMenu, FilterDocker)

	systray.AddSeparator()

	mcpMenu := systray.AddMenuItem("MCP Interface", "AI Model Context Protocol Status")
	mcpStatus := mcpMenu.AddSubMenuItem("Status: Running on port 47474", "")
	mcpStatus.Disable()
	
	mcpCopy := mcpMenu.AddSubMenuItem("Copy Local Endpoint", "")
	go func() {
		for range mcpCopy.ClickedCh {
			clipboard.WriteAll("http://127.0.0.1:47474/list_ports")
		}
	}()

	systray.AddSeparator()
	
	prefsMenu := systray.AddMenuItem("Preferences", "")
	startOnBootMenu := prefsMenu.AddSubMenuItemCheckbox("Start on Boot", "Run PORTACE automatically when Windows starts", isAutoStartEnabled())
	
	go func() {
		for range startOnBootMenu.ClickedCh {
			if startOnBootMenu.Checked() {
				err := setAutoStart(false)
				if err == nil {
					startOnBootMenu.Uncheck()
				} else {
					log.Println("Failed to disable auto start:", err)
				}
			} else {
				err := setAutoStart(true)
				if err == nil {
					startOnBootMenu.Check()
				} else {
					log.Println("Failed to enable auto start:", err)
				}
			}
		}
	}()

	quitBtn := systray.AddMenuItem("Quit", "Quit PORTACE")
	go func() {
		<-quitBtn.ClickedCh
		systray.Quit()
	}()

	go pollPorts()
}

func handleFilter(menu *systray.MenuItem, f FilterType) {
	for range menu.ClickedCh {
		menuMutex.Lock()
		currentFilter = f
		menuMutex.Unlock()
		updateFilterChecks()
		updateMenu() // Force immediate update
	}
}

func updateFilterChecks() {
	menuMutex.Lock()
	f := currentFilter
	menuMutex.Unlock()

	filterAllMenu.Uncheck()
	filterDevMenu.Uncheck()
	filterInfraMenu.Uncheck()
	filterDockerMenu.Uncheck()

	switch f {
	case FilterAll:
		filterAllMenu.Check()
	case FilterDev:
		filterDevMenu.Check()
	case FilterInfra:
		filterInfraMenu.Check()
	case FilterDocker:
		filterDockerMenu.Check()
	}
}

func pollPorts() {
	updateMenu()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		updateMenu()
	}
}

func updateMenu() {
	ports, err := scanner.GetActivePorts()
	if err != nil {
		log.Println("Error getting ports:", err)
		return
	}

	// Sort ports numerically
	sort.Slice(ports, func(i, j int) bool {
		return ports[i].Port < ports[j].Port
	})

	menuMutex.Lock()
	defer menuMutex.Unlock()

	f := currentFilter

	// Filter the list
	var filtered []scanner.PortProcess
	for _, p := range ports {
		if f == FilterAll {
			filtered = append(filtered, p)
			continue
		}

		if f == FilterDocker && p.IsDocker {
			filtered = append(filtered, p)
			continue
		}

		if f == FilterDev && p.Category == "Dev Tools" {
			filtered = append(filtered, p)
			continue
		}

		if f == FilterInfra && p.Category == "Infrastructure" {
			filtered = append(filtered, p)
			continue
		}
	}

	displayCount := len(filtered)
	if displayCount > MAX_DISPLAY_ITEMS {
		displayCount = MAX_DISPLAY_ITEMS
	}

	// Render Top Items
	for i := 0; i < MAX_DISPLAY_ITEMS; i++ {
		if i < displayCount {
			p := filtered[i]
			
			var title string
			if p.IsDocker {
				title = fmt.Sprintf("%d \u2022 %s [DOCKER: %s]", p.Port, p.Name, p.Container)
			} else {
				title = fmt.Sprintf("%d \u2022 %s", p.Port, p.Name)
			}

			displayItems[i].Pid = p.Pid
			displayItems[i].Port = p.Port
			displayItems[i].Title = title

			displayItems[i].Menu.SetTitle(title)
			displayItems[i].PidMenu.SetTitle(fmt.Sprintf("PID %d", p.Pid))
			displayItems[i].Menu.Show()

			if p.Pid == 0 || p.Pid == 4 || p.Port == 47474 { // MCP port guardrail
				displayItems[i].KillMenu.Disable()
			} else {
				displayItems[i].KillMenu.Enable()
			}
		} else {
			displayItems[i].Menu.Hide()
		}
	}
}

func onExit() {
}

func setAutoStart(enable bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	if enable {
		execPath, _ := os.Executable()
		return k.SetStringValue("PORTACE", execPath)
	} else {
		return k.DeleteValue("PORTACE")
	}
}

func isAutoStartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()

	_, _, err = k.GetStringValue("PORTACE")
	return err == nil
}
