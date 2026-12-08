// CI/CD конвейер RentEstate: тесты → сборка образов → публикация в реестр →
// развёртывание в Kubernetes. Требуются учётные данные Jenkins:
//   registry-creds — логин/пароль Docker-реестра, kubeconfig — файл доступа к кластеру.
def services = [
  'auth-service'       : 'services/auth',
  'property-service'   : 'services/property',
  'lease-service'      : 'services/lease',
  'integration-service': 'services/integration',
  'api-gateway'        : 'gateway',
  'onec-odata-mock'    : 'mocks/onec-odata',
]

pipeline {
  agent any
  options {
    timestamps()
    timeout(time: 40, unit: 'MINUTES')
    buildDiscarder(logRotator(numToKeepStr: '20'))
  }
  environment {
    REGISTRY = 'registry.rentestate.local:5000'
    TAG      = "${env.GIT_COMMIT ? env.GIT_COMMIT.take(7) : env.BUILD_NUMBER}"
  }

  stages {
    stage('Checkout') {
      steps { checkout scm }
    }

    stage('Tests') {
      parallel {
        stage('Go: vet + unit tests') {
          agent { docker { image 'golang:1.24'; reuseNode true } }
          steps {
            sh 'go mod download && go vet ./... && go test -race -count=1 ./...'
          }
        }
        stage('Web: typecheck + build') {
          agent { docker { image 'node:22-alpine'; reuseNode true } }
          steps {
            dir('web') { sh 'npm ci && npm run build' }
          }
        }
      }
    }

    stage('Build images') {
      steps {
        script {
          services.each { name, path ->
            sh "docker build --build-arg SERVICE=${path} -t ${REGISTRY}/rentestate/${name}:${TAG} ."
          }
          sh "docker build -t ${REGISTRY}/rentestate/web:${TAG} web"
        }
      }
    }

    stage('Push') {
      when { branch 'main' }
      steps {
        withCredentials([usernamePassword(credentialsId: 'registry-creds', usernameVariable: 'U', passwordVariable: 'P')]) {
          sh 'echo "$P" | docker login $REGISTRY -u "$U" --password-stdin'
          script {
            (services.keySet() + ['web']).each { name ->
              sh "docker push ${REGISTRY}/rentestate/${name}:${TAG}"
            }
          }
        }
      }
    }

    stage('Deploy to Kubernetes') {
      when { branch 'main' }
      steps {
        withCredentials([file(credentialsId: 'kubeconfig', variable: 'KUBECONFIG')]) {
          dir('deploy/k8s') {
            script {
              (services.keySet() + ['web']).each { name ->
                sh "kustomize edit set image rentestate/${name}=${REGISTRY}/rentestate/${name}:${TAG}"
              }
            }
            sh 'kubectl apply -k .'
          }
          script {
            ['auth-service', 'property-service', 'lease-service', 'integration-service', 'api-gateway', 'web'].each { d ->
              sh "kubectl -n rentestate rollout status deployment/${d} --timeout=180s"
            }
          }
        }
      }
    }

    stage('Smoke test') {
      when { branch 'main' }
      steps {
        sh '''curl -sf -H "Content-Type: application/json" \
          -d '{"query":"{ properties(limit:1){ total } }"}' http://rentestate.local/graphql'''
      }
    }
  }

  post {
    failure { echo 'Сборка завершилась с ошибкой — развёртывание не выполнялось.' }
    always  { cleanWs() }
  }
}
