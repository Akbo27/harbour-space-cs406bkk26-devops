
pipeline {
    agent any

    tools {
        go "1.27.3"
    }

    triggers {
        pollSCM('H/5 * * * *')
    }

    environment {
        IMAGE_NAME = 'ttl.sh/cs406-app-akbo-20261214:1h'
    }

    stages {
        stage('Check Jenkins Public IP') {
            steps {
                sh 'curl -s https://api.ipify.org'
            }
        }

        stage('Test EC2 SSH Connection') {
            steps {
                withCredentials([
                    sshUserPrivateKey(
                        credentialsId: 'aws-ec2-ssh',
                        keyFileVariable: 'SSH_KEY',
                        usernameVariable: 'SSH_USER'
                    )
                ]) {
                    sh '''
                        ssh -i "$SSH_KEY" \
                            -o BatchMode=yes \
                            -o StrictHostKeyChecking=no \
                            "$SSH_USER@3.107.38.226" \
                            'hostname'
                    '''
                }
            }
        }

        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Build Image') {
            steps {
                sh '''
                    docker build -t cs406-app:${BUILD_NUMBER} .
                    docker tag cs406-app:${BUILD_NUMBER} ${IMAGE_NAME}
                '''
            }
        }

        stage('Push Image') {
            steps {
                sh 'docker push ${IMAGE_NAME}'
            }
        }

        stage('Deploy to Kubernetes') {
            steps {
                withKubeConfig([
                    credentialsId: 'kubernetes-token',
                    serverUrl: 'https://kubernetes:6443'
                ]) {
                    sh 'kubectl apply -f k8s/pod.yaml'
                }
            }
        }

        stage('Verify Deployment') {
            steps {
                withKubeConfig([
                    credentialsId: 'kubernetes-token',
                    serverUrl: 'https://kubernetes:6443'
                ]) {
                    sh 'kubectl get pod myapp'
                }
            }
        }
    }
}
