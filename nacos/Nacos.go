package nacos

import (
	"bytes"
	"errors"
	"ezone.ksyun.com/ezone/ksyun-online/ksyun-golang-common/util"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"strconv"
	"strings"
	"sync"
)

// NacosConfig represents the configuration for NacosMiddleware.
type NacosConfig struct {
	ServerAddr  string `json:"serverAddr"`
	NameSpaceId string `json:"nameSpaceId"`
	UserName    string `json:"userName"`
	Password    string `json:"password"`
	LogPath     string `json:"logPath"`
	CachePath   string `json:"cachePath"`
	LogLevel    string `json:"logLevel"`
}

// NacosMiddleware is a middleware for Nacos configuration management.
type NacosMiddleware struct {
	config       *NacosConfig
	client       config_client.IConfigClient
	namingClient naming_client.INamingClient
	initialized  bool
}

var once sync.Once
var NacosInstance *NacosMiddleware

// InitNacos initializes the Nacos middleware.
func InitNacos(config *NacosConfig) {
	logrus.Infof("init nacos config: %v", config)
	once.Do(func() {
		nacosMiddleware := &NacosMiddleware{config: config}
		serverConfigs := parseServerAddresses(config.ServerAddr)

		clientConfig := buildClientConfig(config)

		configClient, err := createConfigClient(serverConfigs, clientConfig)
		if err != nil {
			logrus.Errorf("failed to create Nacos configuration client: %v", err)
			panic(err)
		}

		namingClient, err := createNamingClient(serverConfigs, clientConfig)
		if err != nil {
			logrus.Errorf("failed to create Nacos naming client: %v", err)
			panic(err)
		}
		nacosMiddleware.client = configClient
		nacosMiddleware.namingClient = namingClient
		nacosMiddleware.initialized = true
		NacosInstance = nacosMiddleware
	})
}

// parseServerAddresses parses the server addresses.
func parseServerAddresses(serverAddr string) []constant.ServerConfig {
	var serverConfigs []constant.ServerConfig
	serverAddrSlice := strings.Split(serverAddr, ",")

	for _, addr := range serverAddrSlice {
		if len(addr) == 0 {
			continue
		}
		details := strings.Split(addr, ":")
		config := constant.ServerConfig{}
		if len(details) > 0 {
			config.IpAddr = details[0]
		}
		if len(details) > 1 {
			port, _ := strconv.ParseUint(details[1], 10, 64)
			config.Port = port
		}
		serverConfigs = append(serverConfigs, config)
	}

	return serverConfigs
}

// buildClientConfig builds the Nacos client configuration.
func buildClientConfig(config *NacosConfig) constant.ClientConfig {
	cachePath := config.CachePath
	if util.StringUtils.IsEmpty(cachePath) {
		cachePath = "./configs/nacos/"
	}

	logPath := config.LogPath
	if util.StringUtils.IsEmpty(logPath) {
		logPath = "./logs/"
	}

	logLevel := config.LogLevel
	if util.StringUtils.IsEmpty(logLevel) {
		logLevel = "info"
	}

	return constant.ClientConfig{
		TimeoutMs:            5000,
		NamespaceId:          config.NameSpaceId,
		CacheDir:             cachePath,
		NotLoadCacheAtStart:  true,
		UpdateCacheWhenEmpty: false,
		LogDir:               logPath,
		LogLevel:             logLevel,
		Username:             config.UserName,
		Password:             config.Password,
	}
}

// createConfigClient creates a Nacos configuration client.
func createConfigClient(serverConfigs []constant.ServerConfig, clientConfig constant.ClientConfig) (config_client.IConfigClient, error) {
	return clients.CreateConfigClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
}

// createNamingClient creates a Nacos namingClient.
func createNamingClient(serverConfigs []constant.ServerConfig, clientConfig constant.ClientConfig) (naming_client.INamingClient, error) {
	return clients.CreateNamingClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
}

// ListenConfig listens for Nacos configuration changes with a custom handler.
func (m *NacosMiddleware) ListenConfig(dataId, groupId, format string, obj interface{}) error {
	return m.ListenConfigByCallBack(dataId, groupId, format, obj, nil)
}

// ListenConfig listens for Nacos configuration changes with a custom handler.
func (m *NacosMiddleware) ListenConfigByCallBack(dataId, groupId, format string, obj interface{}, callback func(namespace, group, dataId, data string)) error {
	logrus.Infof("listen nacosConfig dataId: %s, groupId: %s,format :%s", dataId, groupId, format)
	if util.StringUtils.IsEmpty(format) {
		format = "yaml"
	}
	if !m.initialized {
		logrus.Error("nacosMiddleware not initialized")
		return errors.New("nacosMiddleware not initialized")
	}

	data, err := m.client.GetConfig(vo.ConfigParam{
		DataId: dataId,
		Group:  groupId,
	})

	if err != nil {
		logrus.Errorf("Failed to get configuration dataId: %s, groupId: %s, err: %v", dataId, groupId, err)
		return err
	}

	// Update and listen for changes
	err = m.updateAndListenConfig(data, format, dataId, groupId, obj, callback)
	if err != nil {
		logrus.Errorf("Failed to update and listen for changes dataId: %s, groupId: %s, err: %v", dataId, groupId, err)
		return err
	}

	return err
}

// updateAndListenConfig updates the configuration and listens for changes with a custom handler.
func (m *NacosMiddleware) updateAndListenConfig(data, format, dataId, groupId string, obj interface{}, callback func(namespace, group, dataId, data string)) error {
	logrus.Infof("updateAndListenConfig nacosConfig dataId: %s, groupId: %s,format :%s", dataId, groupId, format)
	if err := updateConfig(data, format, obj); err != nil {
		logrus.Errorf("update config failed: %v", err)
		return err
	}

	return m.client.ListenConfig(vo.ConfigParam{
		DataId:   dataId,
		Group:    groupId,
		OnChange: configOnChangeHandlerByCallback(format, obj, callback),
	})
}

// configOnChangeHandler returns a handler function for configuration changes.
func configOnChangeHandlerByCallback(format string, obj interface{}, callback func(namespace, group, dataId, data string)) func(namespace, group, dataId, data string) {
	return func(namespace, group, dataId, data string) {
		logrus.Infof("configOnChangeHandler begin.namespace:%s,group:%s,dataId:%s,data:%s", namespace, group, dataId, data)
		if err := updateConfig(data, format, obj); err != nil {
			logrus.Errorf("Update config failed: %v", err)
		}
		// 调用回调函数
		if callback != nil {
			callback(namespace, group, dataId, data)
		}
	}
}

// configOnChangeHandler returns a handler function for configuration changes.
func configOnChangeHandler(format string, obj interface{}) func(namespace, group, dataId, data string) {
	return func(namespace, group, dataId, data string) {
		logrus.Infof("configOnChangeHandler begin.namespace:%s,group:%s,dataId:%s,data:%s", namespace, group, dataId, data)
		if err := updateConfig(data, format, obj); err != nil {
			logrus.Errorf("Update config failed: %v", err)
		}
	}
}

// updateConfig updates the configuration using Viper.
func updateConfig(data, format string, obj interface{}) error {
	logrus.Infof("update nacosConfig data: %s", data)
	viper.SetConfigType(format)
	if err := viper.ReadConfig(bytes.NewBufferString(data)); err != nil {
		logrus.Errorf("viper.ReadConfig error data: %s", data)
		return err
	}

	if err := viper.Unmarshal(obj); err != nil {
		logrus.Errorf("viper.Unmarshal error data: %s", data)
		return err
	}
	return nil
}

// 注册服务
func (m *NacosMiddleware) RegisterInstance(ip string, port int, appName string) (error, bool) {
	// 注册服务
	logrus.Infof("register server begin.ip :%s,appName :%s,port:%v", ip, appName, port)
	instance, err := m.namingClient.RegisterInstance(vo.RegisterInstanceParam{
		Ip:          ip,
		Port:        uint64(port),
		ServiceName: appName, //服务名称
		Weight:      10,      //服务实例的权重
		Enable:      true,    //服务实例是否可用
		Healthy:     true,    //健康检查
		Ephemeral:   true,    //临时实例
	})

	if err != nil {
		logrus.Errorf("register server error data: %s", err.Error())
		return err, false
	}

	if !instance {
		logrus.Errorf("register server fail,ip :%s,appName :%s,port:%v", ip, appName, port)
	}

	return nil, instance
}

// 取消注册服务
func (m *NacosMiddleware) DeregisterInstance(ip string, port int, appName string) (error, bool) {
	// 注册服务
	logrus.Infof("register server begin.ip :%s,appName :%s,port:%v", ip, appName, port)
	instance, err := m.namingClient.DeregisterInstance(vo.DeregisterInstanceParam{
		Ip:          ip,
		Port:        uint64(port),
		ServiceName: appName, //服务名称
	})

	if err != nil {
		logrus.Errorf("register server error data: %s", err.Error())
		return err, false
	}

	if !instance {
		logrus.Errorf("register server fail,ip :%s,appName :%s,port:%v", ip, appName, port)
	}

	return nil, instance
}
