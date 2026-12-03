package komodor

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceKomodorRole() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.NoZeroValues,
				Description:  "The name of the role.",
			},
			"created_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date and time when the role was created.",
			},

			"updated_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date and time when the role was last updated.",
			},

			"id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The unique identifier of the role.",
			},

			"is_default": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Whether this is the account's default role assigned to new users.",
			},
		},
		CreateContext: resourceKomodorRoleCreate,
		ReadContext:   resourceKomodorRoleRead,
		UpdateContext: resourceKomodorRoleUpdate,
		DeleteContext: resourceKomodorRoleDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "Creates a Komodor RBAC Role that when combined with a Policy,\n\n" +
			"defines a set of actions one can perform on resources through the Komodor Platform",
	}
}

func resourceKomodorRoleCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)

	newRole := &NewRole{
		Name: d.Get("name").(string),
	}

	log.Printf("[DEBUG] Role create configuration: %#v", newRole)
	role, err := client.CreateRole(newRole)
	if err != nil {
		return diag.Errorf("Error creating Role: %s", err)
	}

	d.SetId(role.Id)
	log.Printf("[INFO] Role created successfully. Role Id: %s", role.Id)

	return resourceKomodorRoleRead(ctx, d, meta)
}

func resourceKomodorRoleRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)
	id := d.Id()

	role, statusCode, err := client.GetRole(id)
	if err != nil {
		if statusCode == 404 {
			log.Printf("[DEBUG] Role (%s) was not found - removing from state", d.Id())
			d.SetId("")
			return nil
		}
		return diag.Errorf("Error reading Role: %s", err)
	}

	d.SetId(role.Id)

	if err := d.Set("name", role.Name); err != nil {
		return diag.Errorf("error setting name: %s", err)
	}
	if err := d.Set("created_at", role.CreatedAt); err != nil {
		return diag.Errorf("error setting created_at: %s", err)
	}
	if err := d.Set("updated_at", role.UpdatedAt); err != nil {
		return diag.Errorf("error setting updated_at: %s", err)
	}
	if err := d.Set("is_default", role.IsDefault); err != nil {
		return diag.Errorf("error setting is_default: %s", err)
	}

	return nil
}

func resourceKomodorRoleUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)
	id := d.Id()
	if d.HasChange("name") {
		if d.Get("is_default").(bool) {
			return diag.Errorf("Error updating Role: the account's default role cannot be renamed")
		}

		updatedRole := &NewRole{
			Name: d.Get("name").(string),
		}

		if _, _, err := client.UpdateRole(id, updatedRole); err != nil {
			return diag.Errorf("Error updating Role: %s", err)
		}
	}
	return resourceKomodorRoleRead(ctx, d, meta)
}

func resourceKomodorRoleDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*Client)
	id := d.Id()

	if d.Get("is_default").(bool) {
		return diag.Errorf("Error deleting Role: the account's default role cannot be deleted")
	}

	log.Printf("[INFO] Deleting Role: %s", id)
	if err := client.DeleteRole(id); err != nil {
		return diag.Errorf("Error deleting Role: %s", err)
	}

	d.SetId("")
	return nil
}
