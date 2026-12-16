package main

import (
	"errors"
	"net"
	"net/mail"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"golang.org/x/exp/slices"
)

type NfsProvisionerConfig struct {
	server       string
	path         string
	mountOptions string
}

func (config *NfsProvisionerConfig) validate() error {
	if config.server == "" {
		return errors.New("NFS server is empty.")
	}
	if config.path == "" {
		return errors.New("NFS path is empty.")
	}
	return nil
}

type PrometheusConfig struct {
	alertmanagerStorageSizeGi int
	grafanaStorageSizeGi      int
	prometheusStorageSizeGi   int
	storageClass              string
	grafanaRootUrl            string
	adapterLang               string
	adapterSignature          string
	dingTalkEnabled           bool
	dingTalkToken             string
	dingTalkSecret            string
	feishuEnabled             bool
	feishuToken               string
	feishuSecret              string
	weChatEnabled             bool
	weChatToken               string
	emailEnabled              bool
	emailSmarthost            string
	emailFrom                 string
	emailTo                   string
	emailUsername             string
	emailPassword             string
	nodeAffinity              bool
	node                      string
	taintNode                 bool
}

func (config *PrometheusConfig) validate() error {
	if config.alertmanagerStorageSizeGi == 0 {
		return errors.New("Alert manager storage size is 0.")
	}
	if config.grafanaStorageSizeGi == 0 {
		return errors.New("Grafana storage size is 0.")
	}
	if config.prometheusStorageSizeGi == 0 {
		return errors.New("Prometheus storage size is 0.")
	}
	if config.storageClass == "" {
		return errors.New("Prometheus storage class is empty.")
	}
	if config.grafanaRootUrl == "" {
		return errors.New("Grafana root URL is empty.")
	}
	if config.nodeAffinity && config.node == "" {
		return errors.New("Node must be selected when node affinity is enabled.")
	}

	switch config.adapterLang {
	case "zh", "en":
	default:
		config.adapterLang = "zh"
	}

	config.adapterSignature = strings.TrimSpace(config.adapterSignature)
	if config.adapterSignature == "" {
		config.adapterSignature = "monitoring"
	}

	config.dingTalkToken = strings.TrimSpace(config.dingTalkToken)
	config.dingTalkSecret = strings.TrimSpace(config.dingTalkSecret)
	config.feishuToken = strings.TrimSpace(config.feishuToken)
	config.feishuSecret = strings.TrimSpace(config.feishuSecret)
	config.weChatToken = strings.TrimSpace(config.weChatToken)
	config.emailSmarthost = strings.TrimSpace(config.emailSmarthost)
	config.emailFrom = strings.TrimSpace(config.emailFrom)
	config.emailTo = strings.TrimSpace(config.emailTo)
	config.emailUsername = strings.TrimSpace(config.emailUsername)
	config.emailPassword = strings.TrimSpace(config.emailPassword)

	if config.dingTalkEnabled {
		if config.dingTalkToken == "" {
			return errors.New("DingTalk bot token is required when DingTalk notifications are enabled.")
		}
		if config.dingTalkSecret == "" {
			return errors.New("DingTalk bot secret is required when DingTalk notifications are enabled.")
		}
		if strings.Contains(config.dingTalkToken, "://") {
			return errors.New("DingTalk bot token must be the access_token value, not the full webhook URL.")
		}
	}
	if config.feishuEnabled {
		if config.feishuToken == "" {
			return errors.New("Feishu bot token is required when Feishu notifications are enabled.")
		}
		if config.feishuSecret == "" {
			return errors.New("Feishu bot secret is required when Feishu notifications are enabled.")
		}
		if strings.Contains(config.feishuToken, "://") {
			return errors.New("Feishu bot token must be the webhook path token, not the full webhook URL.")
		}
	}
	if config.weChatEnabled {
		if config.weChatToken == "" {
			return errors.New("WeChat bot key is required when WeChat notifications are enabled.")
		}
		if strings.Contains(config.weChatToken, "://") {
			return errors.New("WeChat bot key must be the webhook key value, not the full webhook URL.")
		}
	}
	if config.emailEnabled {
		if config.emailSmarthost == "" {
			return errors.New("Email SMTP host is required when email notifications are enabled.")
		}
		host, port, err := net.SplitHostPort(config.emailSmarthost)
		if err != nil || host == "" {
			return errors.New("Email SMTP host must be host:port, for example smtp.example.com:587.")
		}
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return errors.New("Email SMTP port must be a number between 1 and 65535.")
		}
		if config.emailFrom == "" {
			return errors.New("Email from address is required when email notifications are enabled.")
		}
		if _, err := mail.ParseAddress(config.emailFrom); err != nil {
			return errors.New("Email from address is invalid.")
		}
		if config.emailTo == "" {
			return errors.New("Email to address is required when email notifications are enabled.")
		}
		if _, err := mail.ParseAddressList(config.emailTo); err != nil {
			return errors.New("Email to address is invalid. Use comma separated email addresses.")
		}
		if (config.emailUsername == "") != (config.emailPassword == "") {
			return errors.New("Email username and password must both be set, or both be empty.")
		}
	}

	return nil
}

type LoggingConfig struct {
	collectNamespaces            string
	storageClass                 string
	storageSizeGi                int
	retentionDays                int
	retentionMaxDiskUsagePercent int
	nodeAffinity                 bool
	node                         string
	taintNode                    bool
	errorLogAlert                bool
	enableMonitoring             bool
}

func (config *LoggingConfig) validate() error {
	if config.storageSizeGi == 0 {
		return errors.New("VictoriaLogs storage size is 0.")
	}
	if config.retentionDays == 0 {
		return errors.New("VictoriaLogs retention days is 0.")
	}
	if config.retentionMaxDiskUsagePercent < 1 || config.retentionMaxDiskUsagePercent > 100 {
		return errors.New("VictoriaLogs max disk usage percent must be between 1 and 100.")
	}
	if config.storageClass == "" {
		return errors.New("VictoriaLogs storage class is empty.")
	}
	if config.nodeAffinity && config.node == "" {
		return errors.New("Node must be selected when node affinity is enabled.")
	}
	return nil
}

type PermissionManagerConfig struct {
	clusterName    string
	clusterAddress string
}

func (config *PermissionManagerConfig) validate() error {
	if config.clusterName == "" {
		return errors.New("Cluster name is empty.")
	}
	if config.clusterAddress == "" {
		return errors.New("Cluster address is empty.")
	}
	return nil
}

var installLocalPathProvisioner = false
var installNfsProvisioner = false
var installPrometheus = false
var installLogging = false
var installPermissionManager = false
var installK8sTunnelServer = false

var localPathProvisionerPath = "/data/local-path-provisioner"

var nfsProvisionerConfig = NfsProvisionerConfig{
	server:       "",
	path:         "/",
	mountOptions: "vers=3,nolock,proto=tcp,rsize=1048576,wsize=1048576,hard,timeo=600,retrans=2,noresvport",
}

var prometheusConfig = PrometheusConfig{
	alertmanagerStorageSizeGi: 10,
	grafanaStorageSizeGi:      5,
	prometheusStorageSizeGi:   10,
	storageClass:              "",
	grafanaRootUrl:            "",
	adapterLang:               "zh",
	adapterSignature:          "monitoring",
	dingTalkEnabled:           false,
	feishuEnabled:             false,
	weChatEnabled:             false,
	emailEnabled:              false,
}

var loggingConfig = LoggingConfig{
	collectNamespaces:            "",
	storageClass:                 "",
	storageSizeGi:                20,
	retentionDays:                365,
	retentionMaxDiskUsagePercent: 90,
	nodeAffinity:                 true,
	errorLogAlert:                false,
	enableMonitoring:             false,
}

var permissionManagerConfig = PermissionManagerConfig{
	clusterName:    "cluster.local",
	clusterAddress: "https://lb-apiserver.kubernetes.local:6443",
}

var storageClasses []string
var clusterNodes []string
var packages = []string{"Local-Path Provisioner", "NFS Provisioner", "Prometheus", "Logging", "Permission Manager", "K8s Tunnel Server"}
var listPackages = tview.NewList()
var formPackage = tview.NewForm()
var adapterStateLoaded bool

func initFlexPackages() {
	if !adapterStateLoaded {
		adapterStateLoaded = true
		restoreAdapterState()
	}

	storageClasses = mergeStorageClasses(getStorageClasses(), prometheusConfig.storageClass, loggingConfig.storageClass)
	clusterNodes = getNodeNames()
	flexPackages.Clear()
	flexList := tview.NewFlex()
	flexList.SetTitle("Packages").SetBorder(true)

	if listPackages.GetItemCount() == 0 {
		for index, item := range packages {
			listPackages.AddItem(item, "", rune(97+index), nil)
		}

		mainText, _ := listPackages.GetItemText(0)
		selectPackage(0, mainText)

		listPackages.SetChangedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
			selectPackage(index, mainText)
		})
	}

	formDown := tview.NewForm()
	formDown.AddButton("Next", func() {
		if installLocalPathProvisioner {
			if localPathProvisionerPath == "" {
				showErrorModal("Local-Path Provisioner path is empty.")
				return
			}
		}

		if installNfsProvisioner {
			err := nfsProvisionerConfig.validate()
			if err != nil {
				showErrorModal(err.Error())
				return
			}
		}

		if installPrometheus {
			err := prometheusConfig.validate()
			if err != nil {
				showErrorModal(err.Error())
				return
			}
		}

		if installLogging {
			err := loggingConfig.validate()
			if err != nil {
				showErrorModal(err.Error())
				return
			}
		}

		if installK8sTunnelServer && net.ParseIP(basicInfo.host) != nil {
			showErrorModal("K8s Tunnel Server requires a DNS cluster hostname, but Cluster DNS or IP is the IP address " + basicInfo.host + ".")
			return
		}

		initFlexMirror()
		pages.SwitchToPage("Mirror")
	})

	formDown.AddButton("Back", func() {
		pages.SwitchToPage("Basic Info")
	})

	formDown.AddButton("Quit", func() {
		showQuitModal()
	})

	flexList.
		AddItem(listPackages, 0, 1, true).
		AddItem(formPackage, 0, 3, false)

	flexPackages.SetDirection(tview.FlexRow).
		AddItem(flexList, 0, 1, true).
		AddItem(formDown, 3, 1, false)

	app.SetFocus(flexList)
	app.SetFocus(listPackages)

	listPackages.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlN {
			app.SetFocus(formPackage)
		}
		if event.Key() == tcell.KeyCtrlP {
			app.SetFocus(formDown)
		}
		return event
	})

	formPackage.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlN {
			app.SetFocus(formDown)
		}
		if event.Key() == tcell.KeyCtrlP {
			app.SetFocus(listPackages)
		}
		return event
	})

	formDown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlN {
			app.SetFocus(listPackages)
		}
		if event.Key() == tcell.KeyCtrlP {
			app.SetFocus(formPackage)
		}
		return event
	})
}

// restoreAdapterState repopulates the Packages form from the installed adapter
// and the email password Secret. OM-Kits has no packages-env ConfigMap, so
// without this a re-run with Prometheus selected would silently disable
// alerting and uninstall the adapter.
func restoreAdapterState() {
	output, err := execCommand(
		`kubectl -n monitoring get secret alertmanager-webhook-adapter -o go-template='{{range $k, $v := .data}}{{$k}}={{$v | base64decode}}{{"\n"}}{{end}}' 2>/dev/null`, 0)
	if err == nil {
		applyRestoredAdapterCredentials(parseAdapterCredentials(output))
	}

	emailPassword, err := execCommand(
		`kubectl -n monitoring get secret alertmanager-email-password -o go-template='{{index .data "authPassword" | base64decode}}' 2>/dev/null`, 0)
	if err == nil {
		applyRestoredEmailPassword(string(emailPassword))
	}

	output, err = execCommand(
		`kubectl -n monitoring get deployment alertmanager-webhook-adapter -o go-template='{{range .spec.template.spec.containers}}{{range .args}}{{println .}}{{end}}{{end}}' 2>/dev/null`, 0)
	if err != nil {
		return
	}
	applyRestoredAdapterArgs(strings.Split(string(output), "\n"))
}

func parseAdapterCredentials(output []byte) map[string]string {
	creds := make(map[string]string)
	for _, line := range strings.Split(strings.TrimRight(string(output), "\n"), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			creds[key] = value
		}
	}
	return creds
}

// applyRestoredAdapterCredentials always takes tokens from the adapter Secret.
// Saved answers win for channel enablement, which is a user choice rather than
// a credential.
func applyRestoredAdapterCredentials(creds map[string]string) {
	prometheusConfig.dingTalkToken = creds["DINGTALK_TOKEN"]
	prometheusConfig.dingTalkSecret = creds["DINGTALK_SECRET"]
	prometheusConfig.feishuToken = creds["FEISHU_TOKEN"]
	prometheusConfig.feishuSecret = creds["FEISHU_SECRET"]
	prometheusConfig.weChatToken = creds["WEIXIN_TOKEN"]

	if persistedStateLoaded {
		return
	}
	prometheusConfig.dingTalkEnabled = creds["DINGTALK_TOKEN"] != "" && creds["DINGTALK_SECRET"] != ""
	prometheusConfig.feishuEnabled = creds["FEISHU_TOKEN"] != "" && creds["FEISHU_SECRET"] != ""
	prometheusConfig.weChatEnabled = creds["WEIXIN_TOKEN"] != ""
}

// applyRestoredEmailPassword always fills the SMTP password from the cluster
// Secret; the password is never stored in the state ConfigMap.
func applyRestoredEmailPassword(password string) {
	prometheusConfig.emailPassword = password
}

// applyRestoredAdapterArgs applies adapter settings unless the user's saved
// answers already provided them.
func applyRestoredAdapterArgs(lines []string) {
	if persistedStateLoaded {
		return
	}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "--signature="):
			if signature := strings.TrimPrefix(line, "--signature="); signature != "" {
				prometheusConfig.adapterSignature = signature
			}
		case strings.HasPrefix(line, "--tmpl-lang="):
			if lang := strings.TrimPrefix(line, "--tmpl-lang="); lang == "zh" || lang == "en" {
				prometheusConfig.adapterLang = lang
			}
		}
	}
}

func selectPackage(index int, mainText string) {
	formPackage.Clear(true)
	app.SetFocus(listPackages)
	listPackages.SetItemText(index, mainText, "")
	switch mainText {
	case "Local-Path Provisioner":
		formPackage.AddCheckbox("Install Local-Path Provisioner: ", installLocalPathProvisioner, func(checked bool) {
			installLocalPathProvisioner = checked
			selectPackage(index, mainText)
		})
		if installLocalPathProvisioner {
			listPackages.SetItemText(index, mainText, "Will install")
			formPackage.AddInputField("Path: ", localPathProvisionerPath,
				0, nil, func(text string) {
					localPathProvisionerPath = strings.Trim(text, " ")
				})
		}
	case "NFS Provisioner":
		formPackage.AddCheckbox("Install NFS Provisioner: ", installNfsProvisioner, func(checked bool) {
			installNfsProvisioner = checked
			selectPackage(index, mainText)
		})
		if installNfsProvisioner {
			listPackages.SetItemText(index, mainText, "Will install")
			formPackage.AddInputField("Server: ", nfsProvisionerConfig.server,
				0, nil, func(text string) {
					nfsProvisionerConfig.server = text
				})
			formPackage.AddInputField("Path: ", nfsProvisionerConfig.path,
				0, nil, func(text string) {
					nfsProvisionerConfig.path = text
				})
			formPackage.AddInputField("Mount options: ", nfsProvisionerConfig.mountOptions,
				0, nil, func(text string) {
					nfsProvisionerConfig.mountOptions = text
				})
		}
	case "Prometheus":
		formPackage.AddCheckbox("Install Prometheus: ", installPrometheus, func(checked bool) {
			installPrometheus = checked
			selectPackage(index, mainText)
		})
		if installPrometheus {
			listPackages.SetItemText(index, mainText, "Will install")

			initialOption := slices.Index(storageClasses, prometheusConfig.storageClass)
			formPackage.AddDropDown("Storage Class: ", storageClasses, initialOption, func(option string, optionIndex int) {
				prometheusConfig.storageClass = option
			})
			formPackage.AddInputField("Alert manager storage size (Gi): ", strconv.Itoa(prometheusConfig.alertmanagerStorageSizeGi),
				0, nil, func(text string) {
					prometheusConfig.alertmanagerStorageSizeGi, _ = strconv.Atoi(text)
				})
			formPackage.AddInputField("Grafana storage size (Gi): ", strconv.Itoa(prometheusConfig.grafanaStorageSizeGi),
				0, nil, func(text string) {
					prometheusConfig.grafanaStorageSizeGi, _ = strconv.Atoi(text)
				})
			formPackage.AddInputField("Prometheus storage size (Gi): ", strconv.Itoa(prometheusConfig.prometheusStorageSizeGi),
				0, nil, func(text string) {
					prometheusConfig.prometheusStorageSizeGi, _ = strconv.Atoi(text)
				})
			addNodeAffinityFields(index, mainText, &prometheusConfig.nodeAffinity, &prometheusConfig.node, &prometheusConfig.taintNode)

			if prometheusConfig.grafanaRootUrl == "" {
				prometheusConfig.grafanaRootUrl = "https://" + basicInfo.host + "/grafana"
			}
			formPackage.AddInputField("Grafana root URL: ", prometheusConfig.grafanaRootUrl,
				0, nil, func(text string) {
					prometheusConfig.grafanaRootUrl = text
				})

			adapterLangOptions := []string{"zh", "en"}
			adapterLangIndex := dropdownIndex(adapterLangOptions, prometheusConfig.adapterLang, "zh")
			formPackage.AddDropDown("Alert message language: ", adapterLangOptions, adapterLangIndex,
				func(option string, optionIndex int) {
					prometheusConfig.adapterLang = option
				})
			formPackage.AddInputField("Alert signature: ", prometheusConfig.adapterSignature, 0, nil,
				func(text string) {
					prometheusConfig.adapterSignature = text
				})
			formPackage.AddCheckbox("Enable DingTalk notifications: ", prometheusConfig.dingTalkEnabled, func(checked bool) {
				prometheusConfig.dingTalkEnabled = checked
				selectPackage(index, mainText)
			})
			if prometheusConfig.dingTalkEnabled {
				formPackage.AddInputField("  DingTalk bot token: ", prometheusConfig.dingTalkToken, 0, nil,
					func(text string) {
						prometheusConfig.dingTalkToken = text
					})
				formPackage.AddInputField("  DingTalk bot secret: ", prometheusConfig.dingTalkSecret, 0, nil,
					func(text string) {
						prometheusConfig.dingTalkSecret = text
					})
			}
			formPackage.AddCheckbox("Enable Feishu notifications: ", prometheusConfig.feishuEnabled, func(checked bool) {
				prometheusConfig.feishuEnabled = checked
				selectPackage(index, mainText)
			})
			if prometheusConfig.feishuEnabled {
				formPackage.AddInputField("  Feishu bot token: ", prometheusConfig.feishuToken, 0, nil,
					func(text string) {
						prometheusConfig.feishuToken = text
					})
				formPackage.AddInputField("  Feishu bot secret: ", prometheusConfig.feishuSecret, 0, nil,
					func(text string) {
						prometheusConfig.feishuSecret = text
					})
			}
			formPackage.AddCheckbox("Enable WeChat (WeCom) notifications: ", prometheusConfig.weChatEnabled, func(checked bool) {
				prometheusConfig.weChatEnabled = checked
				selectPackage(index, mainText)
			})
			if prometheusConfig.weChatEnabled {
				formPackage.AddInputField("  WeChat bot key: ", prometheusConfig.weChatToken, 0, nil,
					func(text string) {
						prometheusConfig.weChatToken = text
					})
			}
			formPackage.AddCheckbox("Enable email notifications: ", prometheusConfig.emailEnabled, func(checked bool) {
				prometheusConfig.emailEnabled = checked
				selectPackage(index, mainText)
			})
			if prometheusConfig.emailEnabled {
				formPackage.AddInputField("  SMTP host:port: ", prometheusConfig.emailSmarthost, 0, nil,
					func(text string) {
						prometheusConfig.emailSmarthost = text
					})
				formPackage.AddInputField("  Email from: ", prometheusConfig.emailFrom, 0, nil,
					func(text string) {
						prometheusConfig.emailFrom = text
					})
				formPackage.AddInputField("  Email to: ", prometheusConfig.emailTo, 0, nil,
					func(text string) {
						prometheusConfig.emailTo = text
					})
				formPackage.AddInputField("  SMTP username (optional): ", prometheusConfig.emailUsername, 0, nil,
					func(text string) {
						prometheusConfig.emailUsername = text
					})
				formPackage.AddPasswordField("  SMTP password (optional): ", prometheusConfig.emailPassword, 0, '*',
					func(text string) {
						prometheusConfig.emailPassword = text
					})
			}
		}
	case "Logging":
		formPackage.AddCheckbox("Install Logging: ", installLogging, func(checked bool) {
			installLogging = checked
			selectPackage(index, mainText)
		})
		if installLogging {
			listPackages.SetItemText(index, mainText, "Will install")

			formPackage.AddInputField("Collect logs from namespaces\n (comma separated, empty means all): ", loggingConfig.collectNamespaces,
				0, nil, func(text string) {
					loggingConfig.collectNamespaces = text
				})

			initialOption := slices.Index(storageClasses, loggingConfig.storageClass)
			formPackage.AddDropDown("Storage Class: ", storageClasses, initialOption, func(option string, optionIndex int) {
				loggingConfig.storageClass = option
			})
			formPackage.AddInputField("VictoriaLogs storage size (Gi): ", strconv.Itoa(loggingConfig.storageSizeGi),
				0, nil, func(text string) {
					loggingConfig.storageSizeGi, _ = strconv.Atoi(text)
				})
			formPackage.AddInputField("Log retention (days): ", strconv.Itoa(loggingConfig.retentionDays),
				0, nil, func(text string) {
					loggingConfig.retentionDays, _ = strconv.Atoi(text)
				})
			formPackage.AddInputField("Log max disk usage percent: ", strconv.Itoa(loggingConfig.retentionMaxDiskUsagePercent),
				0, nil, func(text string) {
					loggingConfig.retentionMaxDiskUsagePercent, _ = strconv.Atoi(text)
				})
			addNodeAffinityFields(index, mainText, &loggingConfig.nodeAffinity, &loggingConfig.node, &loggingConfig.taintNode)
			formPackage.AddCheckbox("Send alert when ERROR level log detected: ", loggingConfig.errorLogAlert, func(checked bool) {
				loggingConfig.errorLogAlert = checked
			})
			formPackage.AddCheckbox("Enable monitoring: ", loggingConfig.enableMonitoring, func(checked bool) {
				loggingConfig.enableMonitoring = checked
			})
		}
	case "Permission Manager":
		formPackage.AddCheckbox("Install Permission Manager: ", installPermissionManager, func(checked bool) {
			installPermissionManager = checked
			selectPackage(index, mainText)
		})
		if installPermissionManager {
			listPackages.SetItemText(index, mainText, "Will install")

			formPackage.AddInputField("Cluster name: ", permissionManagerConfig.clusterName,
				0, nil, func(text string) {
					permissionManagerConfig.clusterName = text
				})
			formPackage.AddInputField("Cluster address: ", permissionManagerConfig.clusterAddress,
				0, nil, func(text string) {
					permissionManagerConfig.clusterAddress = text
				})
		}
	case "K8s Tunnel Server":
		formPackage.AddCheckbox("Install K8s Tunnel Server: ", installK8sTunnelServer, func(checked bool) {
			installK8sTunnelServer = checked
			selectPackage(index, mainText)
		})
		if installK8sTunnelServer {
			listPackages.SetItemText(index, mainText, "Will install")
		}
	}
}

// dropdownIndex returns the index of value, falling back to the index of
// fallback (or -1) when value is not one of the options.
func dropdownIndex(options []string, value, fallback string) int {
	if index := slices.Index(options, value); index >= 0 {
		return index
	}
	return slices.Index(options, fallback)
}

// mergeStorageClasses keeps the live cluster list and appends remembered
// classes that are no longer reported by the cluster, so a restored selection
// is still visible in the dropdown.
func mergeStorageClasses(classes []string, saved ...string) []string {
	for _, class := range saved {
		if class != "" && !slices.Contains(classes, class) {
			classes = append(classes, class)
		}
	}
	return classes
}

// addNodeAffinityFields renders the shared "Node affinity" controls used by
// the Prometheus and Logging forms. Checking the box rebuilds the form so the
// node dropdown and taint option appear only when needed.
func addNodeAffinityFields(index int, mainText string, enabled *bool, node *string, taint *bool) {
	formPackage.AddCheckbox("Node affinity: ", *enabled, func(checked bool) {
		*enabled = checked
		selectPackage(index, mainText)
	})
	if *enabled {
		nodeIndex := slices.Index(clusterNodes, *node)
		formPackage.AddDropDown("Node: ", clusterNodes, nodeIndex, func(option string, optionIndex int) {
			*node = option
		})
		formPackage.AddCheckbox("Apply taint to node: ", *taint, func(checked bool) {
			*taint = checked
		})
	}
}

func getNodeNames() []string {
	result, err := execCommand("kubectl get nodes --no-headers -o custom-columns=\":metadata.name\"", 0)
	check(err)

	var nodes []string
	for _, line := range strings.Split(string(result), "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			nodes = append(nodes, name)
		}
	}
	return nodes
}

func getStorageClasses() []string {
	var storageClasses []string

	result, err := execCommand("kubectl get sc --no-headers -o custom-columns=\":metadata.name\"", 0)
	check(err)
	storageClasses = strings.Split(strings.TrimSpace(string(result)), "\n")

	if !slices.Contains(storageClasses, "local-path") {
		storageClasses = append(storageClasses, "local-path")
	}
	if !slices.Contains(storageClasses, "nfs-client") {
		storageClasses = append(storageClasses, "nfs-client")
	}

	return storageClasses
}
