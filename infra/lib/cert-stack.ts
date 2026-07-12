import * as cdk from "aws-cdk-lib";
import * as acm from "aws-cdk-lib/aws-certificatemanager";
import { Construct } from "constructs";

export interface CertStackProps extends cdk.StackProps {
  domainName: string;
}

/**
 * DNS for mauroav.dev lives on Cloudflare, not Route53, so this certificate
 * uses manual DNS validation. `cdk deploy TvSelectorCertStack` will hang at
 * "CREATE_IN_PROGRESS" until the validation CNAME is added — fetch it with:
 *   aws acm list-certificates --profile tvselector --region us-east-1
 *   aws acm describe-certificate --certificate-arn <arn> --profile tvselector --region us-east-1
 * then add the printed CNAME (name -> value) in Cloudflare as DNS-only
 * (grey cloud, not proxied).
 */
export class CertStack extends cdk.Stack {
  public readonly certificate: acm.Certificate;

  constructor(scope: Construct, id: string, props: CertStackProps) {
    super(scope, id, props);

    this.certificate = new acm.Certificate(this, "Certificate", {
      domainName: props.domainName,
      validation: acm.CertificateValidation.fromDns(),
    });

    new cdk.CfnOutput(this, "CertificateArn", { value: this.certificate.certificateArn });
  }
}
