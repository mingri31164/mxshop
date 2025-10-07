package main

import (
	"flag"
	"fmt"
	"google.golang.org/grpc"
	"mxshop/user_srv/handler"
	"mxshop/user_srv/proto"
	"net"
)

/**
 * @Description
 * @Author mingri
 * @Date 2025/10/7 下午4:00
 **/
func main() {
	IP := flag.String("ip", "0.0.0.0", "ip地址")
	Port := flag.Int("port", 10086, "端口号")
	flag.Parse()

	server := grpc.NewServer()
	proto.RegisterUserServer(server, &handler.UserServer{})
	fmt.Println("启动服务器, ip: %s, port: %d", *IP, *Port)
	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", *IP, *Port))
	if err != nil {
		panic("failed to listen:" + err.Error())
	}

	err = server.Serve(lis)
	if err != nil {
		panic("failed to start grpc:" + err.Error())
	}

}
