# INFO: api gateway ----------------------------------------------------------------------

resource "aws_apigatewayv2_api" "http_api" {
  name          = "louapi-http"
  protocol_type = "HTTP"

  cors_configuration {
    allow_origins = [
      "https://admin.yashodhanketkar.com",
      "https://yashodhan-ketkar-admin.web.app",
      "https://yashodhanketkar.com",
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
