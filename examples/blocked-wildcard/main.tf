# Palisade Example: Blocked Wildcard IAM
#
# This plan creates an IAM policy with Action: "*", which grants
# unrestricted access to all AWS services. The block-wildcard-iam
# policy will hard-block this plan.

provider "aws" {
  region = "us-east-1"
}

resource "aws_iam_policy" "admin" {
  name        = "admin-full-access"
  description = "Full admin access - this will be blocked by Palisade"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid      = "FullAccess"
        Effect   = "Allow"
        Action   = "*"
        Resource = "*"
      }
    ]
  })

  tags = {
    Name        = "admin-full-access"
    Environment = "production"
    Team        = "platform"
  }
}

resource "aws_iam_role" "admin" {
  name = "admin-role"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Service = "ec2.amazonaws.com"
        }
        Action = "sts:AssumeRole"
      }
    ]
  })

  tags = {
    Name        = "admin-role"
    Environment = "production"
    Team        = "platform"
  }
}

resource "aws_iam_role_policy_attachment" "admin" {
  role       = aws_iam_role.admin.name
  policy_arn = aws_iam_policy.admin.arn
}
