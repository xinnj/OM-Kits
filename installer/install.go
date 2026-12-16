package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type task struct {
	name    string
	command string
	envs    []string
}

var flexTop = tview.NewFlex()
var listTask *tview.List
var process *os.Process
var processState *os.ProcessState
var abortButton *tview.Button
var backButton *tview.Button
var quitButton *tview.Button
var logContent *tview.TextView
var stopTimer = make(chan bool)
var installWarning string

func initFlexInstall() {
	flexInstall.Clear()
	flexTop.Clear()
	flexTop.SetTitle("Install").SetBorder(true)

	tasks, envs := buildTasks()

	listTask = tview.NewList()
	for index, task := range tasks {
		listTask.AddItem(task.name, "pending", rune(97+index), nil)
	}
	// Disable mouse
	listTask.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
		return action, nil
	})

	process = nil
	processState = nil

	logContent = tview.NewTextView()
	logContent.SetBackgroundColor(tcell.ColorDarkBlue)
	logContent.SetMaxLines(0).
		SetWrap(true).
		SetWordWrap(true).
		SetChangedFunc(func() {
			logContent.ScrollToEnd()
			app.Draw()
		})

	if installWarning != "" {
		fmt.Fprintln(logContent, installWarning)
		installWarning = ""
	}

	flexTop.
		AddItem(listTask, 0, 1, false).
		AddItem(logContent, 0, 3, false)

	formDown := tview.NewForm()
	formDown.AddButton("Abort", func() {
		if process != nil && processState == nil {
			confirmAbort := tview.NewModal().
				SetText("Do you want to abort the execution?").
				AddButtons([]string{"Abort", "Cancel"}).
				SetDoneFunc(func(buttonIndex int, buttonLabel string) {
					if buttonLabel == "Cancel" {
						pages.SwitchToPage("Install")
					}
					if buttonLabel == "Abort" {
						pgid, err := syscall.Getpgid(process.Pid)
						check(err)
						syscall.Kill(-pgid, 15)

						abortButton.SetDisabled(true)
						backButton.SetDisabled(false)
						quitButton.SetDisabled(false)

						pages.SwitchToPage("Install")
					}
				})
			pages.AddPage("Confirm Abort", confirmAbort, true, true)
		}
	})
	abortButton = formDown.GetButton(formDown.GetButtonIndex("Abort"))
	abortButton.SetDisabled(true)

	formDown.AddButton("Back", func() {
		pages.SwitchToPage("Mirror")
	})
	backButton = formDown.GetButton(formDown.GetButtonIndex("Back"))
	backButton.SetDisabled(false)

	formDown.AddButton("Quit", func() {
		showQuitModal()
	})
	quitButton = formDown.GetButton(formDown.GetButtonIndex("Quit"))
	quitButton.SetDisabled(false)

	flexInstall.SetDirection(tview.FlexRow).
		AddItem(flexTop, 0, 1, false).
		AddItem(formDown, 3, 1, true)

	app.SetFocus(formDown)

	flexTop.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlN || event.Key() == tcell.KeyCtrlP {
			app.SetFocus(formDown)
		}
		return event
	})

	formDown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlN || event.Key() == tcell.KeyCtrlP {
			app.SetFocus(flexTop)
		}
		return event
	})

	go startTimer(stopTimer)
	go execTasks(tasks, envs, logContent)
}

func buildTasks() (tasks []task, envs []string) {
	envs = append(envs, "IDO_TIMEZONE="+basicInfo.timezone)
	envs = append(envs, "IDO_CLUSTER_HOSTNAME="+basicInfo.host)

	if net.ParseIP(basicInfo.host) == nil {
		envs = append(envs, "IDO_INGRESS_HOSTNAME="+basicInfo.host)
	} else {
		envs = append(envs, "IDO_INGRESS_HOSTNAME=")
	}

	var clusterUrl string
	if basicInfo.httpsEnabled {
		clusterUrl = "https://" + basicInfo.host
		envs = append(envs, "IDO_CLUSTER_URL="+clusterUrl)
		envs = append(envs, "IDO_TLS_KEY=tls")
		envs = append(envs, "IDO_TLS_HOST="+basicInfo.host)

		switch basicInfo.tlsCert.certMethod {
		case certMethod.defaultTlsSecret:
			envs = append(envs, "IDO_TLS_ACME=false")
			envs = append(envs, "IDO_TLS_SECRET=")
		case certMethod.certManager:
			envs = append(envs, "IDO_TLS_ACME=true")
			envs = append(envs, "IDO_TLS_SECRET="+basicInfo.host)
		}
	} else {
		clusterUrl = "http://" + basicInfo.host
		envs = append(envs, "IDO_CLUSTER_URL="+clusterUrl)
		envs = append(envs, "IDO_TLS_KEY=tls-disabled")
		envs = append(envs, "IDO_TLS_HOST=")
		envs = append(envs, "IDO_TLS_ACME=false")
		envs = append(envs, "IDO_TLS_SECRET=")
	}
	envs = append(envs, "IDO_FORCE_SSL_REDIRECT="+strconv.FormatBool(basicInfo.tlsCert.forceSslRedirect))

	for k, v := range mirrorEnvVars(enableMirror, useOneMirror, oneMirror, mirrors) {
		envs = append(envs, k+"="+v)
	}

	if basicInfo.httpsEnabled && basicInfo.tlsCert.certMethod == certMethod.certManager {
		tasks = append(tasks, task{name: "Install Cert-manager",
			command: "chmod +x packages/cert-manager/install.sh; packages/cert-manager/install.sh"})
		envs = append(envs, "IDO_ACME_EMAIL="+basicInfo.tlsCert.acmeEmail)
	}

	if installLocalPathProvisioner {
		tasks = append(tasks, task{name: "Install Local-Path Provisioner",
			command: "chmod +x packages/storage/local-path/install.sh; packages/storage/local-path/install.sh"})
		envs = append(envs, "IDO_LOCAL_PATH="+localPathProvisionerPath)
	}

	if installNfsProvisioner {
		options := strings.Split(nfsProvisionerConfig.mountOptions, ",")
		optionsString := ""
		if len(options) > 0 {
			for oneOption := range options {
				optionsString = optionsString + "    - " + options[oneOption] + "\n"
			}
		}
		tasks = append(tasks, task{name: "Install NFS Provisioner",
			command: "chmod +x packages/storage/nfs/install.sh; packages/storage/nfs/install.sh"})
		envs = append(envs, "IDO_NFS_SERVER="+nfsProvisionerConfig.server)
		envs = append(envs, "IDO_NFS_PATH="+nfsProvisionerConfig.path)
		envs = append(envs, "IDO_NFS_MOUNTOPTIONS="+optionsString)
	}

	if installPrometheus {
		promEnv := []string{}
		if prometheusConfig.dingTalkEnabled {
			promEnv = append(promEnv,
				"IDO_DINGTALK_TOKEN="+strings.TrimSpace(prometheusConfig.dingTalkToken),
				"IDO_DINGTALK_SECRET="+strings.TrimSpace(prometheusConfig.dingTalkSecret))
		}
		if prometheusConfig.feishuEnabled {
			promEnv = append(promEnv,
				"IDO_FEISHU_TOKEN="+strings.TrimSpace(prometheusConfig.feishuToken),
				"IDO_FEISHU_SECRET="+strings.TrimSpace(prometheusConfig.feishuSecret))
		}
		if prometheusConfig.weChatEnabled {
			promEnv = append(promEnv, "IDO_WECHAT_TOKEN="+strings.TrimSpace(prometheusConfig.weChatToken))
		}
		if prometheusConfig.emailEnabled && prometheusConfig.emailUsername != "" {
			promEnv = append(promEnv, "IDO_EMAIL_PASSWORD="+prometheusConfig.emailPassword)
		}
		tasks = append(tasks, task{name: "Install Prometheus",
			command: "chmod +x packages/prometheus/install.sh; packages/prometheus/install.sh",
			envs:    promEnv})
		envs = append(envs, "IDO_ALERTING_LANG="+prometheusConfig.adapterLang)
		envs = append(envs, "IDO_ALERTING_SIGNATURE="+prometheusConfig.adapterSignature)
		envs = append(envs, "IDO_DINGTALK_ENABLED="+strconv.FormatBool(prometheusConfig.dingTalkEnabled))
		envs = append(envs, "IDO_FEISHU_ENABLED="+strconv.FormatBool(prometheusConfig.feishuEnabled))
		envs = append(envs, "IDO_WECHAT_ENABLED="+strconv.FormatBool(prometheusConfig.weChatEnabled))
		envs = append(envs, "IDO_EMAIL_ENABLED="+strconv.FormatBool(prometheusConfig.emailEnabled))
		envs = append(envs, "IDO_EMAIL_SMARTHOST="+prometheusConfig.emailSmarthost)
		envs = append(envs, "IDO_EMAIL_FROM="+prometheusConfig.emailFrom)
		envs = append(envs, "IDO_EMAIL_TO="+prometheusConfig.emailTo)
		envs = append(envs, "IDO_EMAIL_USERNAME="+prometheusConfig.emailUsername)
		envs = append(envs, "IDO_ALTERMANAGER_STORAGE_SIZE="+strconv.Itoa(prometheusConfig.alertmanagerStorageSizeGi)+"Gi")
		envs = append(envs, "IDO_GRAFANA_STORAGE_SIZE="+strconv.Itoa(prometheusConfig.grafanaStorageSizeGi)+"Gi")
		envs = append(envs, "IDO_PROMETHEUS_STORAGE_SIZE="+strconv.Itoa(prometheusConfig.prometheusStorageSizeGi)+"Gi")
		envs = append(envs, "IDO_PROMETHEUS_STORAGE_CLASS="+prometheusConfig.storageClass)
		envs = append(envs, "IDO_GF_SERVER_ROOT_URL="+prometheusConfig.grafanaRootUrl)

		nodeSelector := `{kubernetes.io/os: linux}`
		node := ""
		if prometheusConfig.nodeAffinity && prometheusConfig.node != "" {
			nodeSelector = `{kubernetes.io/os: linux, monitoring: "yes"}`
			node = prometheusConfig.node
		}
		envs = append(envs, "IDO_PROMETHEUS_NODE_SELECTOR="+nodeSelector)
		// Always tolerating a taint that may not exist is harmless.
		envs = append(envs, `IDO_PROMETHEUS_TOLERATIONS=[{key: monitoring, operator: Equal, value: "yes", effect: NoSchedule}]`)
		envs = append(envs, "IDO_PROMETHEUS_NODE="+node)
		envs = append(envs, "IDO_PROMETHEUS_TAINT_NODE="+strconv.FormatBool(prometheusConfig.nodeAffinity && prometheusConfig.taintNode))
	}

	if installLogging {
		tasks = append(tasks, task{name: "Install Logging",
			command: "chmod +x packages/logging/install.sh; packages/logging/install.sh"})

		var logPath string
		if loggingConfig.collectNamespaces != "" {
			var logPathSlice []string
			logNamespaces := strings.Split(loggingConfig.collectNamespaces, ",")
			for _, namespace := range logNamespaces {
				namespace = strings.Trim(namespace, " ")
				if namespace != "" {
					logPathSlice = append(logPathSlice, "/var/log/containers/*_"+namespace+"_*.log")
				}
			}
			logPath = strings.Join(logPathSlice, ",")
		} else {
			logPath = "/var/log/containers/*.log"
		}

		nodeSelector := "{}"
		node := ""
		if loggingConfig.nodeAffinity && loggingConfig.node != "" {
			nodeSelector = `{logging: "yes"}`
			node = loggingConfig.node
		}
		tolerations := `[{key: logging, operator: Equal, value: "yes", effect: NoSchedule}]`

		alertLogLevel := "none"
		if loggingConfig.errorLogAlert {
			alertLogLevel = "ERROR"
		}

		envs = append(envs, "IDO_FLUENT_LOG_PATH="+logPath)
		envs = append(envs, "IDO_VLS_STORAGE_SIZE="+strconv.Itoa(loggingConfig.storageSizeGi)+"Gi")
		envs = append(envs, "IDO_VLS_STORAGE_CLASS="+loggingConfig.storageClass)
		envs = append(envs, "IDO_VLS_RETENTION_DAYS="+strconv.Itoa(loggingConfig.retentionDays))
		envs = append(envs, "IDO_VLS_RETENTION_MAX_DISK_USAGE_PERCENT="+strconv.Itoa(loggingConfig.retentionMaxDiskUsagePercent))
		envs = append(envs, "IDO_VLS_NODE_SELECTOR="+nodeSelector)
		envs = append(envs, "IDO_VLS_TOLERATIONS="+tolerations)
		envs = append(envs, "IDO_VLS_NODE="+node)
		envs = append(envs, "IDO_VLS_TAINT_NODE="+strconv.FormatBool(loggingConfig.nodeAffinity && loggingConfig.taintNode))
		envs = append(envs, "IDO_LOGGING_ALERT_LOG_LEVEL="+alertLogLevel)
		envs = append(envs, "IDO_LOGGING_MONITORING="+strconv.FormatBool(loggingConfig.enableMonitoring))
	}

	if installPermissionManager {
		tasks = append(tasks, task{name: "Install Permission Manager",
			command: "chmod +x packages/permission-manager/install.sh; packages/permission-manager/install.sh"})
		envs = append(envs, "IDO_PERMISSION_MANAGER_CLUSTER_NAME="+permissionManagerConfig.clusterName)
		envs = append(envs, "IDO_PERMISSION_MANAGER_CLUSTER_ADDRESS="+permissionManagerConfig.clusterAddress)
	}

	if installK8sTunnelServer {
		tasks = append(tasks, task{name: "Install K8s Tunnel Server",
			command: "chmod +x packages/k8s-tunnel-server/install.sh; packages/k8s-tunnel-server/install.sh"})
	}

	tasks = append(tasks, task{name: "Final Check",
		command: "chmod +x packages/final-check.sh; packages/final-check.sh"})

	return
}

func execTasks(tasks []task, envs []string, view *tview.TextView) {
	var logBgColor tcell.Color

	for index, task := range tasks {
		listTask.SetCurrentItem(index)
		mainText, _ := listTask.GetItemText(index)
		listTask.SetItemText(index, mainText, "in-progress...")

		processState = nil

		//cmd := exec.Command("/bin/bash", "-c", "echo '"+command+"'")
		//cmd := exec.Command("/bin/bash", "-c", "export")
		cmd := exec.Command("/bin/bash", "-c", task.command)

		cmd.Dir = appPath

		cmd.Env = os.Environ()
		for _, env := range envs {
			cmd.Env = append(cmd.Env, env)
		}
		for _, env := range task.envs {
			cmd.Env = append(cmd.Env, env)
		}

		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

		stdout, err := cmd.StdoutPipe()
		check(err)
		stderr, err := cmd.StderrPipe()
		check(err)

		err = cmd.Start()
		check(err)
		process = cmd.Process

		abortButton.SetDisabled(false)
		backButton.SetDisabled(true)
		quitButton.SetDisabled(true)

		_, err = io.Copy(view, stdout)
		check(err)

		errBytes, err := io.ReadAll(stderr)
		check(err)

		err = cmd.Wait()
		processState = cmd.ProcessState
		process = nil

		if err != nil {
			view.SetText(view.GetText(false) + "\n" + string(errBytes))
			listTask.SetItemText(index, mainText, "failed!")
			logBgColor = tcell.ColorDarkRed
			break
		} else {
			listTask.SetItemText(index, mainText, "done")
			logBgColor = tcell.ColorDarkGreen
		}
	}

	stopTimer <- true

	app.QueueUpdateDraw(func() {
		logContent.SetBackgroundColor(logBgColor)
		abortButton.SetDisabled(true)
		backButton.SetDisabled(false)
		quitButton.SetDisabled(false)
	})
}

func startTimer(stop chan bool) {
	startTime := time.Now()
	for {
		select {
		case <-stop:
			return
		default:
			app.QueueUpdateDraw(func() {
				flexTop.SetTitle("Install - Time Elapsed: " + time.Since(startTime).Round(time.Second).String())
			})
			time.Sleep(time.Second)
		}
	}
}
