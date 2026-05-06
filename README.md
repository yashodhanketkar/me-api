Yashodhan Ketkar | REST API
===========================

This repository contains the source code for the backend infrastructure, server-side logic, and RESTful API (REST API) of my personal website.

Core architecture
-----------------

### Technologies

This application is built using Golang (go version go1.26.2) on Linux AMD64 platform. It is tested using k6 and manual (web based) testing.

This application uses MongoDB database and connects to it use MongoDB Go Driver (go-mongo-driver/mongodb v1.11.4). Models are defined in the `model` package and decorated with `bson` to communicate with external mongoDB server and `json` tags for API marshaling.

The project uses AWS Lambda (main), CloudFront (CDN) and API Gateway (API) to deploy the application. Terraform is used to manage the infrastructure.

### Security

Authentication is based on JSON Web Token (JWT) and is implemented using the `github.com/golang-jwt/jwt` package.

Cross-site request are handled using AWS API Gateway and CloudFront via Terraform. Cors are enabled only for trusted domains.

Environment variables are stored in `.env` file in development and `.tfvars` for production deployments.

Prerequisites
-------------

-	[Go](https://go.dev/doc/install)
-	[Terraform](https://developer.hashicorp.com/terraform/tutorials/aws-get-started/install-cli)
-	[AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html)

### Optional

-	[Make](https://www.gnu.org/software/make/)
-	[UPX](https://upx.github.io/)

Development
-----------

To initialize the development environment and start the server locally:

1.	Clone the repository.
2.	Configure the `.env` file with help of `.env.example` file.
3.	Run the application:

	```bash
	go run main.go
	```

Development Workflow
--------------------

This project utilizes a `Makefile` to automate common tasks.

-	**Local Development:** `make dev`
-	**Production Build:** `make build` (Includes binary stripping and UPX compression)
-	**Lambda Packaging:** `make build-lambda` (Compiles for Linux/AMD64 and generates `functions.zip`\)

Infrastructure & Deployment
---------------------------

Deployment is automated using Terraform. Required environment variables are stored in `.tfvars` files. The `.tf` file contains the configuration for the infrastructure and outputing post-deployment information.

Each .tf file contains configuration for a specific resource.

```
  provider.tf:   AWS provider configuration
  variables.tf:  Environment variables and secrets
  iam.tf:        IAM configuration
  gateway.tf:    API Gateway configuration
  lambda.tf:     Lambda configuration
  cloudfront.tf: CloudFront configuration
  outputs.tf:    Outputs
```

Legal & Licensing
-----------------

This project is licensed under the [GNU GPLv3.0 License](./LICENSE) - see the [license](./LICENSE) file for details.

### Contribution Policy

This repository is maintained as a personal project. While source code is available under GNU GPLv3.0 License, contributions, pull requests, and issue reports are not currently being accepted.

Users are encouraged to fork this repository for thier own use in accordance with license terms, but author maintains exlusive control over the upstream codebase.
