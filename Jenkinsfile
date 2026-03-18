// Jenkins Pipeline for logging-lib
// This pipeline runs in a container, so the Jenkins agent doesn't need Go installed

pipeline {
    agent any
    
    environment {
        REGISTRY = 'your-docker-registry'  // Replace with your registry
        IMAGE_NAME = 'logging-lib'
        IMAGE_TAG = "${BUILD_NUMBER}"
    }
    
    stages {
        stage('Build Docker Image') {
            steps {
                script {
                    echo "Building Docker image with Go ${GOLANG_VERSION}..."
                    sh 'docker build -t ${IMAGE_NAME}:${IMAGE_TAG} .'
                    sh 'docker tag ${IMAGE_NAME}:${IMAGE_TAG} ${IMAGE_NAME}:latest'
                }
            }
        }
        
        stage('Run Tests in Container') {
            steps {
                script {
                    echo "Running tests inside Docker container..."
                    // The Dockerfile already runs tests, but you can also run them explicitly:
                    sh 'docker run --rm ${IMAGE_NAME}:${IMAGE_TAG} go test -v ./logger/core/... ./logger/zap/...'
                }
            }
        }
        
        stage('Run Demo Application') {
            steps {
                script {
                    echo "Running demo application..."
                    sh 'docker run --rm ${IMAGE_NAME}:${IMAGE_TAG} ./demo'
                }
            }
        }
        
        stage('Push to Registry') {
            when {
                branch 'main'
            }
            steps {
                script {
                    echo "Pushing image to registry..."
                    sh 'docker tag ${IMAGE_NAME}:${IMAGE_TAG} ${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}'
                    sh 'docker push ${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}'
                }
            }
        }
        
        stage('Cleanup') {
            steps {
                script {
                    echo "Cleaning up local images..."
                    sh 'docker rmi ${IMAGE_NAME}:${IMAGE_TAG} ${IMAGE_NAME}:latest || true'
                }
            }
        }
    }
    
    post {
        always {
            echo "Pipeline completed"
        }
        failure {
            echo "Pipeline failed - check logs above"
        }
        success {
            echo "Pipeline succeeded! Image ready for deployment"
        }
    }
}
