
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

        stage('Build Linux Binary') {
            steps {
                sh '''
                    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o main main.go
                '''
            }
        }

        stage('Deploy to EC2') {
            steps {
                withCredentials([
                    sshUserPrivateKey(
                        credentialsId: 'aws-ec2-ssh',
                        keyFileVariable: 'SSH_KEY',
                        usernameVariable: 'SSH_USER'
                    )
                ]) {
                    sh '''
                        scp -i "$SSH_KEY" \
                            -o BatchMode=yes \
                            -o StrictHostKeyChecking=no \
                            main "$SSH_USER@3.107.38.226:/opt/myapp/main.new"

                        ssh -i "$SSH_KEY" \
                            -o BatchMode=yes \
                            -o StrictHostKeyChecking=no \
                            "$SSH_USER@3.107.38.226" \
                            'mv /opt/myapp/main.new /opt/myapp/main &&
                             chmod +x /opt/myapp/main &&
                             sudo systemctl restart myapp &&
                             sudo systemctl is-active myapp'
                    '''
                }
            }
        }

        stage('Verify Deployment') {
            steps {
                sh '''
                    curl --fail --show-error http://3.107.38.226:4444
                '''
            }
        }
    }
}
