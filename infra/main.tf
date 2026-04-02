provider "aws" {
  region = "ap-south-1"
}

# IAM -----------------------------------------------------------------------------------
data "aws_iam_policy_document" "lambda_assume_policy" {
  statement {
    effect = "Allow"

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }

    actions = ["sts:AssumeRole"]
  }
}

resource "aws_iam_role" "lambda_exec" {
  name               = "louapi_lambda_exec"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume_policy.json
}


resource "aws_iam_role_policy_attachment" "lambda_basic" {
  role       = aws_iam_role.lambda_exec.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# Lambda --------------------------------------------------------------------------------
data "archive_file" "lambda_zip" {
  type        = "zip"
  source_file = "${path.module}/../out/bootstrap"
  output_path = "${path.module}/../out/function.zip"
}

resource "aws_lambda_function" "louapi" {
  function_name = "louapi-go"

  filename         = data.archive_file.lambda_zip.output_path
  source_code_hash = data.archive_file.lambda_zip.output_base64sha256

  role = aws_iam_role.lambda_exec.arn

  handler = "bootstrap"
  runtime = "provided.al2023"

  architectures = ["x86_64"]

  memory_size = 128
  timeout     = 10

  environment {
    variables = {
      ME_JWT_SECRET = var.jwt_secret
      MONGO_URI     = var.mongo_uri
    }
  }
}

# API Gateway ----------------------------------------------------------------------------
resource "aws_apigatewayv2_api" "http_api" {
  name          = "louapi-http"
  protocol_type = "HTTP"

  cors_configuration {
    allow_origins = [
      "https://yashodhan-ketkar.web.app",
      "http://localhost:5173"
    ]

    allow_methods     = ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
    allow_headers     = ["Content-Type", "Authorization"]
    max_age           = 300
    allow_credentials = true
  }
}

resource "aws_apigatewayv2_integration" "lambda" {
  api_id = aws_apigatewayv2_api.http_api.id

  integration_type = "AWS_PROXY"
  integration_uri  = aws_lambda_function.louapi.invoke_arn
}

resource "aws_apigatewayv2_route" "any" {
  api_id    = aws_apigatewayv2_api.http_api.id
  route_key = "$default"

  target = "integrations/${aws_apigatewayv2_integration.lambda.id}"
}

resource "aws_apigatewayv2_stage" "default" {
  api_id      = aws_apigatewayv2_api.http_api.id
  name        = "$default"
  auto_deploy = true
}

resource "aws_lambda_permission" "api" {
  statement_id  = "AllowExecutionFromAPIGateway"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.louapi.function_name
  principal     = "apigateway.amazonaws.com"

  source_arn = "${aws_apigatewayv2_api.http_api.execution_arn}/*/*"
}
