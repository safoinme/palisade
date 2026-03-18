# Palisade Example: Risky Delete
#
# This plan deletes an RDS instance, removes a read replica, replaces another,
# and widens a security group to 0.0.0.0/0.
# Expected result: MEDIUM blast radius, block-database-deletion and
# block-security-group-widen trigger approval, decision is REVIEW.

provider "aws" {
  region = "us-east-1"
}

# Deleting the primary database
resource "aws_db_instance" "primary" {
  # This resource is being destroyed (terraform destroy / removed from config)
  # Simulates: terraform plan shows action = ["delete"]
  identifier     = "myapp-primary"
  engine         = "postgres"
  instance_class = "db.r5.large"
  allocated_storage = 100

  tags = {
    Name        = "myapp-primary"
    Environment = "production"
    Team        = "platform"
  }
}

# Deleting a read replica
resource "aws_db_instance" "replica" {
  identifier     = "myapp-replica"
  engine         = "postgres"
  instance_class = "db.r5.large"
  allocated_storage = 100
  replicate_source_db = aws_db_instance.primary.identifier

  tags = {
    Name        = "myapp-replica"
    Environment = "production"
    Team        = "platform"
  }
}

# Replacing a DynamoDB table (force new)
resource "aws_dynamodb_table" "sessions" {
  name         = "myapp-sessions-v2"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "SessionId"

  attribute {
    name = "SessionId"
    type = "S"
  }

  tags = {
    Name        = "myapp-sessions"
    Environment = "production"
    Team        = "platform"
  }
}

# Widening security group to allow all inbound traffic
resource "aws_security_group" "web" {
  name        = "web-sg"
  description = "Web security group"
  vpc_id      = "vpc-abc123"

  ingress {
    from_port   = 443
    to_port     = 443
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name        = "web-sg"
    Environment = "production"
    Team        = "platform"
  }
}
