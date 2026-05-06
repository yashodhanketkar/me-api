# INFO: lambda configuration -------------------------------------------------------------

data "archive_file" "lambda_zip" {
  type        = "zip"
  source_file = "${path.module}/../out/bootstrap"
  output_path = "${path.module}/../out/function.zip"
}

resource "aws_lambda_function" "louapi" {
  function_name    = "louapi-go"
  filename         = data.archive_file.lambda_zip.output_path
  source_code_hash = data.archive_file.lambda_zip.output_base64sha256
  role             = aws_iam_role.lambda_exec.arn
  handler          = "bootstrap"
  runtime          = "provided.al2023"
  architectures    = ["x86_64"]
  memory_size      = 128
  timeout          = 10

  environment {
    variables = {
      ME_JWT_SECRET = var.jwt_secret
      MONGO_URI     = var.mongo_uri
    }
  }
}
