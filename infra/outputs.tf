# INFO: outputs --------------------------------------------------------------------------

output "api_url" {
  description = "Direct access API URL for admin works"
  value       = aws_apigatewayv2_api.http_api.api_endpoint
}

output "cloudfront_url" {
  description = "Cached API URL for main site"
  value       = aws_cloudfront_distribution.api_dist.domain_name
}
