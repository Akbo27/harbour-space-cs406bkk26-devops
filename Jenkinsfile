
pipeline {
    agent any

    tools {
        go "1.27.3"
    }

    triggers {
        pollSCM('H/5 * * * *')
    }

    stages {
        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Build Image') {
            steps {
                sh 'docker build -t docker.io/ak27bo/cs406-app:${BUILD_NUMBER} .'
            }
        }

        stage('Push Image') {
            steps {
                withCredentials([usernamePassword(
                    credentialsId: 'dockerhub',
                    usernameVariable: 'HUB_USER',
                    passwordVariable: 'HUB_TOKEN'
                )]) {
                    sh '''
                        set +x
                        printf '%s' "$HUB_TOKEN" | docker login --username "$HUB_USER" --password-stdin
                        docker push "docker.io/ak27bo/cs406-app:${BUILD_NUMBER}"
                        docker logout
                    '''
                }
            }
        }

        stage('Deploy') {
            steps {
                withCredentials([sshUserPrivateKey(
                    credentialsId: 'target-ssh',
                    keyFileVariable: 'SSH_KEY',
                    usernameVariable: 'SSH_USER'
                )]) {
                    sh '''
                        ssh -o BatchMode=yes \
                            -o StrictHostKeyChecking=yes \
                            -o IdentitiesOnly=yes \
                            -i "$SSH_KEY" \
                            "$SSH_USER@docker" \
                            "docker pull docker.io/ak27bo/cs406-app:${BUILD_NUMBER} &&
                            (docker rm -f cs406-app >/dev/null 2>&1 || true) &&
                            docker run -d --name cs406-app -p 4444:4444 docker.io/ak27bo/cs406-app:${BUILD_NUMBER}"
                    '''
                }
            }
        }
    }
}
