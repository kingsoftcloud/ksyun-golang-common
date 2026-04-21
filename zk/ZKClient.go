package zk

import (
	"bytes"
	_ "compress/flate"
	"compress/gzip"
	"errors"
	"github.com/go-zookeeper/zk"
	"github.com/sirupsen/logrus"
	"io/ioutil"
	"sync"
	"time"
)

var once sync.Once
var ZKClient *ZKClientMiddleware

type ZKClientMiddleware struct {
	Conn    *zk.Conn
	Timeout time.Duration
}

// NodeEventCallback 是一个回调函数类型，当节点数据变化时被调用
type NodeEventCallback func(path string, eventType zk.EventType) (error, string)

// InitZKClient 初始化一个新的 Zookeeper 客户端，并返回 *ZKClientMiddleware 实例
// 可以传递多个服务器地址以便实现负载均衡
func InitZKClient(zkServers []string, timeout time.Duration) error {
	var initError error
	once.Do(func() {
		if ZKClient != nil {
			return
		}
		// 超时控制
		if timeout == 0 {
			timeout = time.Second * 5
		}
		conn, _, err := zk.Connect(zkServers, timeout)
		if err != nil {
			logrus.Errorf("连接 Zookeeper 失败: %v", err)
			initError = err
		}

		logrus.Infof("成功连接到 Zookeeper 集群：%v", zkServers)
		ZKClient = &ZKClientMiddleware{
			Conn:    conn,
			Timeout: timeout,
		}
	})
	return initError

}

// Close 关闭与 Zookeeper 的连接
func (client *ZKClientMiddleware) Close() {
	if client.Conn != nil {
		client.Conn.Close()
		logrus.Infof("Zookeeper 连接已关闭")
	}
}

// 创建临时节点
func (client *ZKClientMiddleware) CreateEphemeralNode(path string, data string) error {
	// 如果节点不存在，则创建一个
	_, err := client.Conn.Create(path, []byte(data), zk.FlagEphemeral, zk.WorldACL(zk.PermAll))
	if err != nil {
		if errors.Is(err, zk.ErrNodeExists) {
			logrus.Errorf("节点 %s 已经存在.\n", path)
			return err
		}
		logrus.Errorf("创建节点失败: %v", err)
		return err
	}
	logrus.Infof("成功创建节点 %s: %s\n", path, data)
	return nil
}

// 创建永久节点
func (client *ZKClientMiddleware) CreatePersistentNode(path string, data string) error {
	// 如果节点不存在，则创建一个
	_, err := client.Conn.Create(path, []byte(data), 0, zk.WorldACL(zk.PermAll))
	if err != nil {
		if errors.Is(err, zk.ErrNodeExists) {
			logrus.Errorf("节点 %s 已经存在.\n", path)
			return err
		}
		logrus.Errorf("创建节点失败: %v", err)
		return err
	}
	logrus.Infof("成功创建节点 %s: %s\n", path, data)
	return nil
}

// SetNode 设置节点数据
func (client *ZKClientMiddleware) SetNode(path string, data string) error {
	_, err := client.Conn.Set(path, []byte(data), -1)
	if err != nil {
		logrus.Errorf("设置节点数据失败: %v", err)
		return err
	}
	logrus.Infof("成功设置节点 %s 的数据: %s\n", path, data)
	return nil
}

// GetNode 获取节点
func (client *ZKClientMiddleware) GetNode(path string) (error, string) {
	exists, _, err := client.Conn.Exists(path)
	if err != nil {
		logrus.Errorf("判断节点是否存在出错: %v", err)
		return err, ""
	}
	if !exists {
		return nil, ""
	}

	data, _, err := client.Conn.Get(path)
	if err != nil {
		logrus.Errorf("获取节点数据失败: %v", err)
		return err, ""
	}

	if isGzipCompressed(data) {
		return decompress(data)
	}

	return nil, string(data)
}

func isGzipCompressed(data []byte) bool {
	return len(data) > 2 && data[0] == 0x1f && data[1] == 0x8b
}

func decompress(data []byte) (error, string) {
	// Create a new gzip reader
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err, ""
	}
	defer func(reader *gzip.Reader) {
		err := reader.Close()
		if err != nil {
			logrus.Errorf("Failed to close reader: %v", err)
		}
	}(reader)

	// Read the decompressed data
	decompressedData, err := ioutil.ReadAll(reader)
	if err != nil {
		return err, ""
	}

	return nil, string(decompressedData)
}

// WatchNode 监听节点的变化
func (client *ZKClientMiddleware) WatchNode(path string, callback NodeEventCallback) {
	go func() {
		for {
			// 使用 existsW 监控节点的变化
			_, _, events, err := client.Conn.ExistsW(path)
			if err != nil {
				logrus.Errorf("监控节点失败: %v", err)
				return
			}
			select {
			case e := <-events:
				err, _ := callback(path, e.Type)
				if err != nil {
					logrus.Errorf("处理事件时出错: %v", err)
					return
				}
			}

		}
	}()

}

// DeleteNode 删除节点
func (client *ZKClientMiddleware) DeleteNode(path string) {
	err := client.Conn.Delete(path, -1)
	if err != nil {
		logrus.Errorf("删除节点失败: %v", err)
	}
	logrus.Infof("成功删除节点 %s\n", path)
}

// 判断odr环境定时任务是否可以运行
var OdrStart = "start"
var OdrJobStorePath = "/cluster/common/odrControl"

func (client *ZKClientMiddleware) IsAllowOdrJobRun() (error, bool) {
	err, result := client.GetNode(OdrJobStorePath)
	logrus.Infof("isAllowOdrJobRun path:%s,result:%v", OdrJobStorePath, result)
	if err != nil {
		logrus.Errorf("isAllowOdrJobRun occur error:%v", err.Error())
		return err, false
	}
	return nil, result == OdrStart
}
