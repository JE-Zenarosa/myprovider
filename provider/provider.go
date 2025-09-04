package provider

import (
    "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Provider() *schema.Provider {
    return &schema.Provider{
        ResourcesMap: map[string]*schema.Resource{
            "myprovider_example": resourceExample(),
        },
    }
}

func resourceExample() *schema.Resource {
    return &schema.Resource{
        Create: func(d *schema.ResourceData, m interface{}) error {
            d.SetId("example-id")
            return nil
        },
        Read: func(d *schema.ResourceData, m interface{}) error {
            return nil
        },
        Update: func(d *schema.ResourceData, m interface{}) error {
            return nil
        },
        Delete: func(d *schema.ResourceData, m interface{}) error {
            d.SetId("")
            return nil
        },
        Schema: map[string]*schema.Schema{
            "name": {
                Type:     schema.TypeString,
                Required: true,
            },
        },
    }
}
