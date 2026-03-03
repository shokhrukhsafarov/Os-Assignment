#include <stdio.h>
#include <netdb.h>
#include <netinet/in.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/types.h>
#include <unistd.h>

#define MAX 80
#define PORT 9090
#define SA struct sockaddr

int main()
{
    int sockfd, connfd;
    socklen_t len;
    struct sockaddr_in servaddr, cli;
    char buff[MAX];
    ssize_t n;

    sockfd = socket(AF_INET, SOCK_STREAM, 0);
    if (sockfd == -1) {
        perror("socket creation failed");
        exit(EXIT_FAILURE);
    }
    printf("Socket successfully created.\n");

    bzero(&servaddr, sizeof(servaddr));
    servaddr.sin_family      = AF_INET;
    servaddr.sin_addr.s_addr = htonl(INADDR_ANY);
    servaddr.sin_port        = htons(PORT);

    if (bind(sockfd, (SA*)&servaddr, sizeof(servaddr)) != 0) {
        perror("socket bind failed");
        close(sockfd);
        exit(EXIT_FAILURE);
    }
    printf("Socket successfully binded.\n");

    if (listen(sockfd, 5) != 0) {
        perror("listen failed");
        close(sockfd);
        exit(EXIT_FAILURE);
    }
    printf("Server listening on port %d.\n", PORT);

    while (1) {
        printf("\nWaiting for a new client to connect...\n");

        len = sizeof(cli);
        connfd = accept(sockfd, (SA*)&cli, &len);
        if (connfd < 0) {
            perror("server accept failed");
            continue; 
        }
        printf("Server accepted a client.\n");

        while (1) {
            bzero(buff, MAX);
            n = read(connfd, buff, sizeof(buff) - 1);
            if (n <= 0) {
                break;
            }
            buff[n] = '\0';
            printf("New connection: %s\n", buff);
        }

        printf("Client disconnected or read error, closing this client connection.\n");
        close(connfd);
    }

    close(sockfd);
    return 0;
}
