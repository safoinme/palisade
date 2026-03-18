# Palisade Example: Safe Create
#
# This plan creates 2 EC2 instances and an encrypted S3 bucket with proper tags.
# Expected result: LOW blast radius, all policies pass, AUTO-APPROVED.

provider "aws" {
  region = "us-east-1"
}

resource "aws_instance" "web" {
  count         = 2
  ami           = "ami-0c55b159cbfafe1f0"
  instance_type = "t3.micro"

  tags = {
    Name        = "web-${count.index}"
    Environment = "dev"
    Team        = "platform"
  }
}

resource "aws_s3_bucket" "assets" {
  bucket = "myapp-assets-2024"

  tags = {
    Name        = "myapp-assets"
    Environment = "dev"
    Team        = "platform"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "assets" {
  bucket = aws_s3_bucket.assets.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}
