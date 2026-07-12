import * as path from "node:path";
import * as cdk from "aws-cdk-lib";
import * as apigwv2 from "aws-cdk-lib/aws-apigatewayv2";
import * as integrations from "aws-cdk-lib/aws-apigatewayv2-integrations";
import * as dynamodb from "aws-cdk-lib/aws-dynamodb";
import * as ssm from "aws-cdk-lib/aws-ssm";
import { Construct } from "constructs";
import { RustLambda } from "./constructs/rust-lambda";

export interface ApiStackProps extends cdk.StackProps {
  table: dynamodb.Table;
}

export class ApiStack extends cdk.Stack {
  public readonly apiUrl: string;

  constructor(scope: Construct, id: string, props: ApiStackProps) {
    super(scope, id, props);

    // Placeholder values — replace via `aws ssm put-parameter --overwrite`
    // after the first deploy (see README). Never commit real secrets here.
    const jwtSecretParam = new ssm.StringParameter(this, "JwtSecretParam", {
      parameterName: "/tvselector/jwt_secret",
      stringValue: "placeholder-replace-after-deploy",
      description: "JWT signing secret — replace with a real random value after first deploy.",
    });

    const tmdbApiKeyParam = new ssm.StringParameter(this, "TmdbApiKeyParam", {
      parameterName: "/tvselector/tmdb_api_key",
      stringValue: "placeholder-replace-after-deploy",
      description: "TMDB Bearer token — replace with the real value after first deploy.",
    });

    const rustLambda = new RustLambda(this, "ApiFunction", {
      workspaceDir: path.join(__dirname, "..", "..", "backend-rust"),
      packageName: "api",
      environment: {
        TABLE_NAME: props.table.tableName,
        JWT_SECRET_PARAM: jwtSecretParam.parameterName,
        TMDB_API_KEY_PARAM: tmdbApiKeyParam.parameterName,
      },
    });

    props.table.grantReadWriteData(rustLambda.function);
    jwtSecretParam.grantRead(rustLambda.function);
    tmdbApiKeyParam.grantRead(rustLambda.function);

    const httpApi = new apigwv2.HttpApi(this, "HttpApi", {
      apiName: "tvselector-api",
      corsPreflight: {
        allowOrigins: ["*"],
        allowMethods: [apigwv2.CorsHttpMethod.ANY],
        allowHeaders: ["*"],
      },
    });

    const integration = new integrations.HttpLambdaIntegration("ApiIntegration", rustLambda.function);

    httpApi.addRoutes({ path: "/register", methods: [apigwv2.HttpMethod.POST], integration });
    httpApi.addRoutes({ path: "/login", methods: [apigwv2.HttpMethod.POST], integration });
    httpApi.addRoutes({ path: "/search", methods: [apigwv2.HttpMethod.GET], integration });
    httpApi.addRoutes({
      path: "/media",
      methods: [apigwv2.HttpMethod.GET, apigwv2.HttpMethod.POST],
      integration,
    });
    httpApi.addRoutes({
      path: "/media/{id}",
      methods: [apigwv2.HttpMethod.PATCH, apigwv2.HttpMethod.DELETE],
      integration,
    });

    this.apiUrl = httpApi.apiEndpoint;

    new cdk.CfnOutput(this, "ApiUrl", { value: httpApi.apiEndpoint });
  }
}
