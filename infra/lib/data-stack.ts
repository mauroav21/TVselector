import * as cdk from "aws-cdk-lib";
import * as dynamodb from "aws-cdk-lib/aws-dynamodb";
import { Construct } from "constructs";

/**
 * Single-table design: USER#<email>/PROFILE (login lookup), USER#<user_id>/
 * MEDIA#<ulid> (per-user media items), USER#<user_id>/IMDBLOCK#<id_imdb>
 * (uniqueness lock), MEDIAID#<ulid>/POINTER (403-vs-404 ownership lookup
 * without a GSI). See backend-rust/crates/repo-dynamo for the access patterns.
 */
export class DataStack extends cdk.Stack {
  public readonly table: dynamodb.Table;

  constructor(scope: Construct, id: string, props?: cdk.StackProps) {
    super(scope, id, props);

    this.table = new dynamodb.Table(this, "MediaTable", {
      tableName: "tvselector-media",
      partitionKey: { name: "PK", type: dynamodb.AttributeType.STRING },
      sortKey: { name: "SK", type: dynamodb.AttributeType.STRING },
      billingMode: dynamodb.BillingMode.PAY_PER_REQUEST,
      pointInTimeRecoverySpecification: { pointInTimeRecoveryEnabled: true },
      removalPolicy: cdk.RemovalPolicy.RETAIN,
    });
  }
}
