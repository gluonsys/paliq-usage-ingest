resource "aws_iam_policy" "authorizer_list_roles_allowed" {
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action   = "iam:ListAttachedRolePolicies"
        Effect   = "Allow"
        Resource = "arn:aws:iam::${var.account_id}:role/*"
      },
      {
        Action   = "iam:ListAttachedUserPolicies"
        Effect   = "Allow"
        Resource = "arn:aws:iam::${var.account_id}:user/*"
      },
      {
        Action   = "iam:GetPolicy"
        Effect   = "Allow"
        Resource = "arn:aws:iam::${var.account_id}:policy/*"
      },
      {
        Action   = "iam:GetPolicyVersion"
        Effect   = "Allow"
        Resource = "arn:aws:iam::${var.account_id}:policy/*"
      }
    ]
  })
}

resource "aws_iam_policy_attachment" "authorizer_list_roles_allowed_attachment" {
  name       = "apigw_authorizer_list_roles_allowed"
  policy_arn = aws_iam_policy.authorizer_list_roles_allowed.arn
  roles = [module.apigw_authorizer.lambda_role_name]
}

resource "aws_iam_policy" "api_key_hash_secret_manage_access_policy" {
  name        = "authorizer-api-key-hash-secret-access-${var.app_environment}"
  policy = <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
          "secretsmanager:GetResourcePolicy",
          "secretsmanager:GetSecretValue",
          "secretsmanager:DescribeSecret",
          "secretsmanager:ListSecretVersionIds"
      ],
      "Resource": "${data.aws_secretsmanager_secret.api_key_hash_salt_store_secret.arn}"
    }
  ]
}
EOF
}