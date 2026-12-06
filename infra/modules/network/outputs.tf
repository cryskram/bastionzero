output "vpc_id" {
  value = aws_vpc.this.id
}

output "subnet_ids" {
  value = { for k, s in aws_subnet.this : k => s.id }
}

output "subnet_cidrs" {
  value = { for k, s in aaws_subnet.this : k => s.cidr_block }
}

output "web_security_group_id" {
  value = aws_security_group.web.id
}
